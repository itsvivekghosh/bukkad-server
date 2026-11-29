package idempotency

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type IdempotencyKey struct {
	Key         string          `json:"key"`
	RequestHash string          `json:"request_hash"`
	Response    json.RawMessage `json:"response"`
	StatusCode  int             `json:"status_code"`
	CreatedAt   time.Time       `json:"created_at"`
	ExpiresAt   time.Time       `json:"expires_at"`
}

type IdempotencyStore interface {
	Save(ctx context.Context, key *IdempotencyKey) error
	Get(ctx context.Context, key string) (*IdempotencyKey, error)
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
}

type RedisIdempotencyStore struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisIdempotencyStore(client *redis.Client, ttl time.Duration) *RedisIdempotencyStore {
	return &RedisIdempotencyStore{
		client: client,
		ttl:    ttl,
	}
}

func (s *RedisIdempotencyStore) Save(ctx context.Context, key *IdempotencyKey) error {
	data, err := json.Marshal(key)
	if err != nil {
		return err
	}

	return s.client.Set(ctx, "idempotency:"+key.Key, data, s.ttl).Err()
}

func (s *RedisIdempotencyStore) Get(ctx context.Context, key string) (*IdempotencyKey, error) {
	data, err := s.client.Get(ctx, "idempotency:"+key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}

	var ik IdempotencyKey
	err = json.Unmarshal(data, &ik)
	if err != nil {
		return nil, err
	}

	if time.Now().After(ik.ExpiresAt) {
		s.Delete(ctx, ik.Key)
		return nil, nil
	}

	return &ik, nil
}

func (s *RedisIdempotencyStore) Delete(ctx context.Context, key string) error {
	return s.client.Del(ctx, "idempotency:"+key).Err()
}

func (s *RedisIdempotencyStore) Exists(ctx context.Context, key string) (bool, error) {
	exists, err := s.client.Exists(ctx, "idempotency:"+key).Result()
	return exists > 0, err
}

type InMemoryIdempotencyStore struct {
	keys map[string]*IdempotencyKey
	mu   sync.RWMutex
}

func NewInMemoryIdempotencyStore() *InMemoryIdempotencyStore {
	s := &InMemoryIdempotencyStore{
		keys: make(map[string]*IdempotencyKey),
	}
	go s.cleanup()
	return s
}

func (s *InMemoryIdempotencyStore) cleanup() {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		s.mu.Lock()
		now := time.Now()
		for k, v := range s.keys {
			if now.After(v.ExpiresAt) {
				delete(s.keys, k)
			}
		}
		s.mu.Unlock()
	}
}

func (s *InMemoryIdempotencyStore) Save(ctx context.Context, key *IdempotencyKey) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys[key.Key] = key
	return nil
}

func (s *InMemoryIdempotencyStore) Get(ctx context.Context, key string) (*IdempotencyKey, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keyData, ok := s.keys[key]
	if !ok {
		return nil, nil
	}

	if time.Now().After(keyData.ExpiresAt) {
		delete(s.keys, key)
		return nil, nil
	}

	return keyData, nil
}

func (s *InMemoryIdempotencyStore) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.keys, key)
	return nil
}

func (s *InMemoryIdempotencyStore) Exists(ctx context.Context, key string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.keys[key]
	return ok, nil
}

type IdempotencyMiddleware struct {
	store IdempotencyStore
}

func NewIdempotencyMiddleware(store IdempotencyStore) *IdempotencyMiddleware {
	return &IdempotencyMiddleware{store: store}
}

func (m *IdempotencyMiddleware) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("Idempotency-Key")
			if key == "" {
				next.ServeHTTP(w, r)
				return
			}

			existing, err := m.store.Get(r.Context(), key)
			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			if existing != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(existing.StatusCode)
				w.Write(existing.Response)
				return
			}

			// Capture response
			rec := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK, body: &bytes.Buffer{}}
			next.ServeHTTP(rec, r)

			// Save idempotency key
			keyData := &IdempotencyKey{
				Key:         key,
				RequestHash: hashRequest(r),
				Response:    rec.body.Bytes(),
				StatusCode:  rec.statusCode,
				CreatedAt:   time.Now(),
				ExpiresAt:   time.Now().Add(24 * time.Hour),
			}

			m.store.Save(r.Context(), keyData)
		})
	}
}

func hashRequest(r *http.Request) string {
	// Simplified - in production, hash the request body and relevant headers
	return fmt.Sprintf("%s-%s-%d", r.Method, r.URL.Path, time.Now().UnixNano())
}

type responseRecorder struct {
	http.ResponseWriter
	body       *bytes.Buffer
	statusCode int
}

func (r *responseRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

func GenerateIdempotencyKey() string {
	return fmt.Sprintf("%s-%d", uuid.New().String(), time.Now().UnixNano())
}

func ValidateIdempotencyKey(key string) bool {
	// Validate UUID format
	_, err := uuid.Parse(key)
	return err == nil
}