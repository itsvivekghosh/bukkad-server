package cache

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildKey(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		query  url.Values
		want   string
	}{
		{
			name:   "no query",
			method: "GET",
			path:   "/api/v1/restaurants/public",
			query:  nil,
			want:   "GET:/api/v1/restaurants/public",
		},
		{
			name:   "single query",
			method: "get",
			path:   "/api/v1/restaurants/public",
			query:  url.Values{"city": {"Bangalore"}},
			want:   "GET:/api/v1/restaurants/public?city=Bangalore",
		},
		{
			name:   "query keys sorted",
			method: "GET",
			path:   "/search",
			query:  url.Values{"z": {"1"}, "a": {"2"}},
			want:   "GET:/search?a=2&z=1",
		},
		{
			name:   "multi values sorted",
			method: "GET",
			path:   "/search",
			query:  url.Values{"tag": {"b", "a"}},
			want:   "GET:/search?tag=a&tag=b",
		},
		{
			name:   "empty query map",
			method: "GET",
			path:   "/health",
			query:  url.Values{},
			want:   "GET:/health",
		},
		{
			name:   "escaping applied",
			method: "GET",
			path:   "/search",
			query:  url.Values{"q": {"a b&c"}},
			want:   "GET:/search?q=a+b%26c",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, BuildKey(tc.method, tc.path, tc.query))
		})
	}
}

func TestTTLCacheSetGetVary(t *testing.T) {
	c := New(time.Minute, 10)
	defer c.Close()

	entry := Entry{Status: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: []byte(`{"ok":true}`)}

	// Vary on Accept-Language: two variants under the same key.
	c.Set("GET:/x", entry, []string{"Accept-Language"}, enReqHeader(), time.Minute)

	enReq := http.Header{"Accept-Language": {"en"}}
	frReq := http.Header{"Accept-Language": {"fr"}}

	// Only the "en" variant was stored; "fr" must miss.
	got, ok := c.Get("GET:/x", enReq)
	require.True(t, ok)
	assert.Equal(t, entry.Body, got.Body)

	_, ok = c.Get("GET:/x", frReq)
	assert.False(t, ok)

	// Storing the "fr" variant makes it retrievable.
	c.Set("GET:/x", Entry{Status: http.StatusOK, Body: []byte("fr")}, []string{"Accept-Language"}, frReq, time.Minute)
	got, ok = c.Get("GET:/x", frReq)
	require.True(t, ok)
	assert.Equal(t, []byte("fr"), got.Body)
}

func enReqHeader() http.Header {
	return http.Header{"Accept-Language": {"en"}}
}

func TestTTLCacheExpiry(t *testing.T) {
	c := New(20*time.Millisecond, 10)
	defer c.Close()

	c.Set("GET:/short", Entry{Status: 200, Body: []byte("x")}, nil, http.Header{}, 10*time.Millisecond)
	_, ok := c.Get("GET:/short", http.Header{})
	require.True(t, ok)

	time.Sleep(30 * time.Millisecond)
	_, ok = c.Get("GET:/short", http.Header{})
	assert.False(t, ok, "entry should have expired")
}