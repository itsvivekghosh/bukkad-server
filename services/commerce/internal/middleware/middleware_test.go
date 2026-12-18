package middleware

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	goredis "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

type fakeRedisState struct {
	mu      sync.Mutex
	replies []string
	next    int
}

func (s *fakeRedisState) reply() (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.next >= len(s.replies) {
		return "", false
	}
	reply := s.replies[s.next]
	s.next++
	return reply, true
}

func readRESPCommand(reader *bufio.Reader) ([]string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "*") {
		return strings.Fields(line), nil
	}
	count, err := strconv.Atoi(strings.TrimPrefix(line, "*"))
	if err != nil {
		return nil, err
	}
	args := make([]string, 0, count)
	for i := 0; i < count; i++ {
		header, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		length, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(header), "$")))
		if err != nil {
			return nil, err
		}
		value := make([]byte, length+2)
		if _, err := io.ReadFull(reader, value); err != nil {
			return nil, err
		}
		args = append(args, string(value[:length]))
	}
	return args, nil
}

func serveFakeRedis(conn net.Conn, state *fakeRedisState) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for {
		args, err := readRESPCommand(reader)
		if err != nil {
			return
		}
		if len(args) == 0 {
			_, _ = conn.Write([]byte("-ERR empty command\r\n"))
			return
		}
		switch strings.ToUpper(args[0]) {
		case "HELLO":
			_, _ = conn.Write([]byte("%1\r\n+proto\r\n:2\r\n"))
		case "CLIENT":
			_, _ = conn.Write([]byte("+OK\r\n"))
		case "PING":
			_, _ = conn.Write([]byte("+PONG\r\n"))
		case "EVAL":
			reply, ok := state.reply()
			if !ok {
				_, _ = conn.Write([]byte("-ERR no scripted reply\r\n"))
				return
			}
			_, _ = conn.Write([]byte(reply))
		default:
			_, _ = conn.Write([]byte("-ERR unexpected command\r\n"))
			return
		}
	}
}

func startFakeRedis(t *testing.T, replies ...string) *goredis.Client {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })

	state := &fakeRedisState{replies: replies}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go serveFakeRedis(conn, state)
		}
	}()

	client := goredis.NewClient(&goredis.Options{
		Addr:            ln.Addr().String(),
		Protocol:        2,
		DisableIdentity: true,
		MaxRetries:      -1,
		ReadTimeout:     500 * time.Millisecond,
		WriteTimeout:    500 * time.Millisecond,
		Dialer: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return net.Dial(network, addr)
		},
	})
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func newTestApp() *fiber.App {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })
	return app
}

func doRequest(t *testing.T, app *fiber.App, method, path string, headers map[string]string) *http.Response {
	t.Helper()
	req := httptestNewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := app.Test(req)
	require.NoError(t, err)
	return resp
}

func httptestNewRequest(method, path string, body interface{}) *http.Request {
	var r io.Reader
	switch b := body.(type) {
	case nil:
		r = nil
	case string:
		r = strings.NewReader(b)
	case []byte:
		r = bytes.NewReader(b)
	default:
		r = strings.NewReader(fmt.Sprint(b))
	}
	req, err := http.NewRequest(method, path, r)
	if err != nil {
		panic(err)
	}
	if r != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}

func decodeBody(t *testing.T, resp *http.Response) map[string]interface{} {
	t.Helper()
	var body map[string]interface{}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	return body
}

func TestRequestIDUsesProvided(t *testing.T) {
	app := newTestApp()
	app.Use(RequestID())
	app.Get("/", func(c *fiber.Ctx) error {
		require.Equal(t, "fixed-id", c.Get("X-Request-ID"))
		require.Equal(t, "fixed-id", c.Locals("request_id"))
		return c.SendString("ok")
	})
	resp := doRequest(t, app, "GET", "/", nil)
	defer resp.Body.Close()
	require.Equal(t, 200, resp.StatusCode)
}

func TestRequestIDGenerates(t *testing.T) {
	app := newTestApp()
	app.Use(RequestID())
	app.Get("/", func(c *fiber.Ctx) error {
		id := c.Get("X-Request-ID")
		require.NotEmpty(t, id)
		require.Equal(t, id, c.Locals("request_id"))
		return c.SendString(id)
	})
	resp := doRequest(t, app, "GET", "/", nil)
	defer resp.Body.Close()
	require.Equal(t, 200, resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NotEmpty(t, body)
}

func TestHardenedCORSOptionsAndOrigins(t *testing.T) {
	cfg := SecurityHeadersCfg{
		Enabled:          true,
		AllowedOrigins:   []string{"https://app.bhukkad.in"},
		AllowCredentials: true,
		EnableHSTS:       true,
		HSTSMaxAge:       31536000,
		CSP:              "default-src 'self'",
	}
	app := fiber.New()
	app.Use(HardenedCORS(cfg))
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp := doRequest(t, app, "OPTIONS", "/", nil)
	defer resp.Body.Close()
	require.Equal(t, 204, resp.StatusCode)
	require.Equal(t, "https://app.bhukkad.in", resp.Header.Get("Access-Control-Allow-Origin"))
	require.Equal(t, "true", resp.Header.Get("Access-Control-Allow-Credentials"))
	require.Equal(t, "86400", resp.Header.Get("Access-Control-Max-Age"))
	require.Contains(t, resp.Header.Get("Access-Control-Allow-Methods"), "DELETE")
	require.Contains(t, resp.Header.Get("Access-Control-Allow-Headers"), "X-API-Key")

	resp2 := doRequest(t, app, "GET", "/", nil)
	defer resp2.Body.Close()
	require.Equal(t, "https://app.bhukkad.in", resp2.Header.Get("Access-Control-Allow-Origin"))
	require.Equal(t, "true", resp2.Header.Get("Access-Control-Allow-Credentials"))
}

func TestHardenedCORSDisallowedOriginFallsBack(t *testing.T) {
	app := fiber.New()
	app.Use(HardenedCORS(SecurityHeadersCfg{AllowedOrigins: []string{"https://a.example"}}))
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp := doRequest(t, app, "GET", "/", map[string]string{"Origin": "https://evil.example"})
	defer resp.Body.Close()
	require.Equal(t, "https://a.example", resp.Header.Get("Access-Control-Allow-Origin"))
	require.Empty(t, resp.Header.Get("Access-Control-Allow-Credentials"))
}

func TestHardenedCORSNoOrigins(t *testing.T) {
	app := fiber.New()
	app.Use(HardenedCORS(SecurityHeadersCfg{AllowedOrigins: nil}))
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })
	resp := doRequest(t, app, "GET", "/", map[string]string{"Origin": "https://whatever.example"})
	defer resp.Body.Close()
	require.Empty(t, resp.Header.Get("Access-Control-Allow-Origin"))
}

func TestRateLimiterAllowsUnderLimit(t *testing.T) {
	rdb := startFakeRedis(t, "*2\r\n:1\r\n:1\r\n")
	rl := NewRateLimiter(rdb, 10, 100, time.Minute, nil)
	app := fiber.New()
	app.Use(rl.Middleware())
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp := doRequest(t, app, "GET", "/", nil)
	defer resp.Body.Close()
	require.Equal(t, 200, resp.StatusCode)
}

func TestRateLimiterBlocksIP(t *testing.T) {
	rdb := startFakeRedis(t, "*2\r\n:0\r\n:50\r\n")
	rl := NewRateLimiter(rdb, 1, 100, time.Minute, nil)
	app := fiber.New()
	app.Use(rl.Middleware())
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp := doRequest(t, app, "GET", "/", nil)
	defer resp.Body.Close()
	require.Equal(t, 429, resp.StatusCode)
	body := decodeBody(t, resp)
	require.Equal(t, "rate limit exceeded", body["error"])
	require.Equal(t, float64(1), body["limit"])
	require.Equal(t, "ip", body["scope"])
	require.Contains(t, body["window"], "1m0s")
}

func TestRateLimiterBlocksAPIKey(t *testing.T) {
	rdb := startFakeRedis(t, "*2\r\n:1\r\n:1\r\n", "*2\r\n:0\r\n:5\r\n")
	rl := NewRateLimiter(rdb, 1000, 1, time.Minute, nil)
	app := fiber.New()
	app.Use(rl.Middleware())
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp := doRequest(t, app, "GET", "/", map[string]string{"X-API-Key": "key1"})
	defer resp.Body.Close()
	require.Equal(t, 429, resp.StatusCode)
	body := decodeBody(t, resp)
	require.Equal(t, float64(1), body["limit"])
	require.Equal(t, "api_key", body["scope"])
}

func TestRateLimiterBearerTokenFallback(t *testing.T) {
	rdb := startFakeRedis(t, "*2\r\n:1\r\n:1\r\n", "*2\r\n:1\r\n:1\r\n")
	rl := NewRateLimiter(rdb, 1000, 1000, time.Minute, nil)
	app := fiber.New()
	app.Use(rl.Middleware())
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp := doRequest(t, app, "GET", "/", map[string]string{"Authorization": "Bearer tok"})
	defer resp.Body.Close()
	require.Equal(t, 200, resp.StatusCode)
}

func TestRateLimiterUsesEndpointLimit(t *testing.T) {
	rdb := startFakeRedis(t, "*2\r\n:0\r\n:1\r\n")
	rl := NewRateLimiter(rdb, 1000, 1000, time.Minute, map[string]endpointLimit{
		"/strict": {IPLimit: 1, KeyLimit: 1},
	})
	app := fiber.New()
	app.Use(rl.Middleware())
	app.Get("/strict", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp := doRequest(t, app, "GET", "/strict", nil)
	defer resp.Body.Close()
	require.Equal(t, 429, resp.StatusCode)
}

func TestRateLimiterFailsOpenOnRedisError(t *testing.T) {
	rdb := goredis.NewClient(&goredis.Options{Addr: "127.0.0.1:1", DialTimeout: 100 * time.Millisecond, ReadTimeout: 100 * time.Millisecond})
	rl := NewRateLimiter(rdb, 1, 1, time.Minute, nil)
	app := fiber.New()
	app.Use(rl.Middleware())
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp := doRequest(t, app, "GET", "/", nil)
	defer resp.Body.Close()
	require.Equal(t, 200, resp.StatusCode)
}

func TestRateLimiterDefaultsWhenZero(t *testing.T) {
	rdb := startFakeRedis(t, "*2\r\n:1\r\n:1\r\n")
	rl := NewRateLimiter(rdb, 0, 0, time.Minute, nil)
	app := fiber.New()
	app.Use(rl.Middleware())
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })
	resp := doRequest(t, app, "GET", "/", nil)
	defer resp.Body.Close()
	require.Equal(t, 200, resp.StatusCode)
}

func TestRateLimiterCheckTypeSwitch(t *testing.T) {
	cases := []struct {
		name   string
		reply  string
		expect int
	}{
		{"int64", ":1\r\n", 200},
		{"empty-array", "*0\r\n", 429},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rdb := startFakeRedis(t, tc.reply)
			rl := NewRateLimiter(rdb, 1, 1000, time.Minute, nil)
			app := fiber.New()
			app.Use(rl.Middleware())
			app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })
			resp := doRequest(t, app, "GET", "/", nil)
			defer resp.Body.Close()
			require.Equal(t, tc.expect, resp.StatusCode)
		})
	}
}