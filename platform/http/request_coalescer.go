package http

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"
)

// ErrCoalescedTooLarge is returned when a coalesced response exceeds the
// buffering cap; callers should retry without coalescing (direct call).
var ErrCoalescedTooLarge = errors.New("coalesced response exceeds buffer cap")

const maxCoalescedBody = 8 << 20 // 8 MiB

// RequestCoalescer deduplicates concurrent identical GET requests: the
// first caller (leader) executes the request, followers wait for its
// buffered result. The response body is read fully once and each caller
// receives an independent clone, so concurrent readers never race on a
// shared Body. The coalescing key includes Authorization/Cookie/tenant
// headers (hashed) so responses are never shared across identities.
type RequestCoalescer struct {
	mu       sync.Mutex
	inFlight map[string]*coalescedRequest
}

type coalescedRequest struct {
	result chan *coalescedResult
}

type coalescedResult struct {
	status  int
	header  http.Header
	body    []byte
	proto   string
	cookies []*http.Cookie
	err     error
}

func NewRequestCoalescer() *RequestCoalescer {
	return &RequestCoalescer{
		inFlight: make(map[string]*coalescedRequest),
	}
}

func coalesceKey(req *http.Request) string {
	h := sha256.New()
	h.Write([]byte(req.Method + " " + req.URL.String()))
	for _, name := range []string{"Authorization", "Cookie", "X-Tenant-Id", "Accept-Language"} {
		h.Write([]byte(name + ":" + req.Header.Get(name) + "|"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func cloneResponse(res *coalescedResult) *http.Response {
	if res.err != nil {
		return nil
	}
	body := make([]byte, len(res.body))
	copy(body, res.body)
	header := res.header.Clone()
	return &http.Response{
		StatusCode:    res.status,
		Status:        http.StatusText(res.status),
		Proto:         res.proto,
		Header:        header,
		Body:          io.NopCloser(bytes.NewReader(body)),
		ContentLength: int64(len(body)),
	}
}

// Do executes req, coalescing with an identical in-flight GET request.
func (rc *RequestCoalescer) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	if req.Method != http.MethodGet {
		client := GetHTTPClient()
		defer PutHTTPClient(client)
		return client.Do(req.WithContext(ctx))
	}
	key := coalesceKey(req)

	rc.mu.Lock()
	if existing, ok := rc.inFlight[key]; ok {
		rc.mu.Unlock()
		select {
		case result := <-existing.result:
			if result.err != nil {
				return nil, result.err
			}
			return cloneResponse(result), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	cr := &coalescedRequest{result: make(chan *coalescedResult, 1)}
	rc.inFlight[key] = cr
	rc.mu.Unlock()

	go func() {
		client := GetHTTPClient()
		defer PutHTTPClient(client)
		// Leader runs on a detached context: one caller's disconnect must
		// not fail every follower. Bounded by a hard timeout instead.
		leaderCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		resp, err := client.Do(req.WithContext(leaderCtx))
		res := &coalescedResult{err: err}
		if err == nil {
			res.status = resp.StatusCode
			res.proto = resp.Proto
			res.header = resp.Header.Clone()
			res.cookies = resp.Cookies()
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxCoalescedBody+1))
			resp.Body.Close()
			if readErr != nil {
				res.err = readErr
			} else if len(body) > maxCoalescedBody {
				res.err = ErrCoalescedTooLarge
			} else {
				res.body = body
			}
		}
		cr.result <- res
		close(cr.result)
		rc.mu.Lock()
		delete(rc.inFlight, key)
		rc.mu.Unlock()
	}()

	select {
	case result := <-cr.result:
		if result.err != nil {
			return nil, result.err
		}
		return cloneResponse(result), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

var GlobalCoalescer = NewRequestCoalescer()
