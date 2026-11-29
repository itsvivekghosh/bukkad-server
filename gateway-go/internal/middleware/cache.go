package middleware

import (
	"bytes"
	"net/http"
	"strings"
	"time"

	"github.com/bhukkad/gateway-go/internal/cache"
	"github.com/gin-gonic/gin"
)

// CacheConfig configures the response cache middleware.
type CacheConfig struct {
	TTL               time.Duration
	CacheablePrefixes []string
	MaxBodyBytes      int64
}

// ResponseCache serves GET requests from an in-memory TTL cache keyed by
// method+path+query and stores successful upstream responses. Responses that
// vary on request headers (Vary) are stored per-variant, and already-encoded
// (gzip/br) responses are never cached so content negotiation stays correct.
func ResponseCache(store *cache.TTLCache, cfg CacheConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		req := c.Request
		if req.Method != http.MethodGet || !cacheablePath(req.URL.Path, cfg.CacheablePrefixes) {
			c.Next()
			return
		}
		// Never serve cached content to an authenticated caller.
		if req.Header.Get("Authorization") != "" {
			c.Next()
			return
		}

		key := cache.BuildKey(req.Method, req.URL.Path, req.URL.Query())
		if entry, ok := store.Get(key, req.Header); ok {
			replay(c, entry)
			return
		}

		cw := &captureWriter{ResponseWriter: c.Writer, limit: cfg.MaxBodyBytes}
		c.Writer = cw
		c.Next()

		if cw.skip || cw.buf.Len() == 0 {
			return
		}
		if cw.Status() != http.StatusOK {
			return
		}
		respHeader := c.Writer.Header()
		if enc := respHeader.Get("Content-Encoding"); enc != "" && !strings.EqualFold(enc, "identity") {
			return
		}

		body := append([]byte(nil), cw.buf.Bytes()...)
		entry := cache.Entry{
			Status: cw.Status(),
			Header: sanitizeStoredHeader(respHeader, len(body)),
			Body:   body,
		}
		vary := respHeader.Values("Vary")
		store.Set(key, entry, vary, req.Header, cfg.TTL)
		c.Header("X-Cache", "MISS")
	}
}

// cacheablePath reports whether path should be cached.
func cacheablePath(path string, prefixes []string) bool {
	if len(prefixes) == 0 {
		return true
	}
	for _, p := range prefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// replay writes a cached entry to the client.
func replay(c *gin.Context, entry cache.Entry) {
	dst := c.Writer.Header()
	for k, v := range entry.Header {
		dst[k] = append([]string(nil), v...)
	}
	dst.Set("Content-Length", itoa(len(entry.Body)))
	c.Header("X-Cache", "HIT")
	c.Status(entry.Status)
	_, _ = c.Writer.Write(entry.Body)
	c.Abort()
}

// sanitizeStoredHeader clones the response headers safe for storage: hop-by-hop
// and per-response headers are removed and Content-Length is recomputed.
func sanitizeStoredHeader(src http.Header, bodyLen int) http.Header {
	out := make(http.Header, len(src))
	for k, v := range src {
		if IsHopByHop(k) {
			continue
		}
		if strings.EqualFold(k, "Set-Cookie") {
			continue
		}
		if strings.EqualFold(k, "Content-Length") {
			continue
		}
		out[k] = append([]string(nil), v...)
	}
	out.Set("Content-Length", itoa(bodyLen))
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// captureWriter tees response writes into a bounded buffer while forwarding
// them to the underlying writer.
type captureWriter struct {
	gin.ResponseWriter
	buf   bytes.Buffer
	limit int64
	skip  bool
}

func (w *captureWriter) Write(b []byte) (int, error) {
	w.capture(b)
	return w.ResponseWriter.Write(b)
}

func (w *captureWriter) WriteString(s string) (int, error) {
	w.capture([]byte(s))
	return w.ResponseWriter.WriteString(s)
}

func (w *captureWriter) capture(b []byte) {
	if w.skip || w.limit <= 0 {
		if w.limit <= 0 {
			w.skip = true
		}
		return
	}
	remaining := w.limit - int64(w.buf.Len())
	if remaining <= 0 {
		w.skip = true
		return
	}
	if int64(len(b)) > remaining {
		w.buf.Write(b[:remaining])
		w.skip = true
		return
	}
	w.buf.Write(b)
}