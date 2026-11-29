package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/bhukkad/engagement-go/internal/model"
	"github.com/bhukkad/engagement-go/internal/repository"
	"github.com/bhukkad/engagement-go/internal/service"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/bhukkad/platform-go/v2/kafka"
	"github.com/bhukkad/platform-go/v2/observability/metrics"
	"github.com/bhukkad/platform-go/v2/observability/tracing"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	kafkaio "github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testJWTSecret = "engagement-test-secret"

type stubTokenStore struct{}

func (stubTokenStore) StoreRefreshToken(ctx context.Context, userID, token, sessionID string, expiry time.Duration) error {
	return nil
}
func (stubTokenStore) GetRefreshToken(ctx context.Context, token string) (*auth.RefreshToken, error) {
	return nil, nil
}
func (stubTokenStore) RevokeRefreshToken(ctx context.Context, token string) error { return nil }
func (stubTokenStore) RevokeUserTokens(ctx context.Context, userID string) error  { return nil }
func (stubTokenStore) IsTokenRevoked(ctx context.Context, token string) (bool, error) {
	return false, nil
}
func (stubTokenStore) StoreAccessToken(ctx context.Context, token string, claims *auth.Claims, expiry time.Duration) error {
	return nil
}
func (stubTokenStore) GetAccessToken(ctx context.Context, token string) (*auth.Claims, error) {
	return nil, nil
}

func newTestAuthService() *auth.AuthService {
	cfg := auth.DefaultAuthConfig()
	cfg.JWTSecret = testJWTSecret
	return auth.NewAuthService(cfg, nil, stubTokenStore{}, nil)
}

func newTestToken(t *testing.T, userID uuid.UUID) string {
	t.Helper()
	now := time.Now()
	claims := &auth.Claims{
		UserID: userID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    "bhukkad",
			Audience:  jwt.ClaimStrings{"bhukkad-api"},
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
			NotBefore: jwt.NewNumericDate(now.Add(-time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testJWTSecret))
	require.NoError(t, err)
	return signed
}

// newTestKafkaProducer builds a Producer whose unexported writer has no broker
// address, so event publishing fails fast instead of dialing.
func newTestKafkaProducer(t *testing.T) *kafka.Producer {
	t.Helper()
	p := &kafka.Producer{}
	rv := reflect.ValueOf(p).Elem()

	metricsField := rv.FieldByName("metrics")
	reflect.NewAt(metricsField.Type(), unsafe.Pointer(metricsField.UnsafeAddr())).
		Elem().Set(reflect.ValueOf(&kafka.ProducerMetrics{}))

	writerField := rv.FieldByName("writer")
	writer := &kafkaio.Writer{Topic: "test"}
	reflect.NewAt(writerField.Type(), unsafe.Pointer(writerField.UnsafeAddr())).
		Elem().Set(reflect.ValueOf(writer))

	return p
}

type testEnv struct {
	router  *gin.Engine
	handler *EngagementHandler
	token   string
	userID  uuid.UUID
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	return newTestEnvWithDB(t, newFakePool(t))
}

func newTestEnvWithDB(t *testing.T, db *database.Pool) *testEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)

	svc := service.NewEngagementService(
		repository.NewReviewRepository(db),
		repository.NewSocialRepository(db),
		repository.NewNotificationRepository(db),
		repository.NewGamificationRepository(db),
		repository.NewReferralRepository(db),
		repository.NewFraudRepository(db),
		repository.NewLiveStreamRepository(db),
		repository.NewSurveyRepository(db),
		repository.NewGrowthRepository(db),
		repository.NewSupportRepository(db),
		newTestKafkaProducer(t),
		nil,
	)

	authSvc := newTestAuthService()
	m := metrics.New(metrics.Config{Enabled: true, Namespace: "engagement_test"})
	tracer, err := tracing.New(tracing.Config{Enabled: false})
	require.NoError(t, err)

	h := NewEngagementHandler(svc, authSvc, m, tracer)

	router := gin.New()
	api := router.Group("/api/v1")
	h.RegisterRoutes(api)

	userID := uuid.New()
	return &testEnv{router: router, handler: h, token: newTestToken(t, userID), userID: userID}
}

func (e *testEnv) do(t *testing.T, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return w
}

func TestRegisterRoutes(t *testing.T) {
	env := newTestEnv(t)

	registered := make(map[string]bool, len(env.router.Routes()))
	for _, route := range env.router.Routes() {
		registered[route.Method+" "+route.Path] = true
	}

	expected := []string{
		"GET /api/v1/reviews/entity/:entity_type/:entity_id",
		"POST /api/v1/reviews/replies/:id",
		"GET /api/v1/reviews/replies/:id",
		"POST /api/v1/reviews/helpful/:id",
		"GET /api/v1/posts/feed",
		"GET /api/v1/posts/:id",
		"POST /api/v1/posts/:id/comments",
		"GET /api/v1/posts/:id/comments",
		"POST /api/v1/posts/:id/like",
		"GET /api/v1/notifications",
		"PUT /api/v1/notifications/:id/read",
		"POST /api/v1/notifications/send",
		"GET /api/v1/notifications/templates",
		"GET /api/v1/notifications/preferences",
		"PUT /api/v1/notifications/preferences",
		"GET /api/v1/notifications/unread-count",
		"GET /api/v1/badges",
		"GET /api/v1/badges/user",
		"POST /api/v1/badges/:id/award",
		"POST /api/v1/badges/:id/progress",
		"GET /api/v1/leaderboard",
		"POST /api/v1/leaderboard/compute",
		"POST /api/v1/referrals",
		"GET /api/v1/referrals/code/:code",
		"POST /api/v1/referrals/apply",
		"POST /api/v1/referrals/complete",
		"GET /api/v1/referrals/list",
		"GET /api/v1/referrals/rewards",
		"POST /api/v1/reviews",
		"POST /api/v1/posts",
		"GET /api/v1/reviews/moderation",
		"PUT /api/v1/reviews/moderate/:id",
	}
	for _, route := range expected {
		assert.True(t, registered[route], "missing route %s", route)
	}
	assert.GreaterOrEqual(t, len(env.router.Routes()), len(expected))
}

func TestPublicRoutes(t *testing.T) {
	env := newTestEnv(t)
	id := uuid.New().String()

	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{name: "list reviews by entity", method: http.MethodGet, path: "/api/v1/reviews/entity/restaurant/" + id, want: http.StatusOK},
		{name: "invalid entity id", method: http.MethodGet, path: "/api/v1/reviews/entity/restaurant/not-a-uuid", want: http.StatusBadRequest},
		{name: "list review replies", method: http.MethodGet, path: "/api/v1/reviews/replies/" + id, want: http.StatusOK},
		{name: "invalid review id for replies", method: http.MethodGet, path: "/api/v1/reviews/replies/not-a-uuid", want: http.StatusBadRequest},
		{name: "list comments", method: http.MethodGet, path: "/api/v1/posts/" + id + "/comments", want: http.StatusInternalServerError},
		{name: "invalid post id for comments", method: http.MethodGet, path: "/api/v1/posts/not-a-uuid/comments", want: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := env.do(t, tt.method, tt.path, "", "")
			assert.Equal(t, tt.want, w.Code)
		})
	}
}

func TestProtectedRoutes(t *testing.T) {
	env := newTestEnv(t)
	id := uuid.New().String()

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		want   int
	}{
		{name: "create review", method: http.MethodPost, path: "/api/v1/reviews", body: `{"entity_type":"restaurant","entity_id":"` + id + `","rating":4.5,"content":"good"}`, want: http.StatusCreated},
		{name: "create review bad json", method: http.MethodPost, path: "/api/v1/reviews", body: `{`, want: http.StatusBadRequest},
		{name: "create post", method: http.MethodPost, path: "/api/v1/posts", body: `{"content":"hello"}`, want: http.StatusCreated},
		{name: "create post bad json", method: http.MethodPost, path: "/api/v1/posts", body: `{`, want: http.StatusBadRequest},
		{name: "get feed", method: http.MethodGet, path: "/api/v1/posts/feed", want: http.StatusOK},
		{name: "get post not found", method: http.MethodGet, path: "/api/v1/posts/" + id, want: http.StatusInternalServerError},
		{name: "get post invalid id", method: http.MethodGet, path: "/api/v1/posts/not-a-uuid", want: http.StatusBadRequest},
		{name: "create comment", method: http.MethodPost, path: "/api/v1/posts/" + id + "/comments", body: `{"content":"nice"}`, want: http.StatusCreated},
		{name: "create comment empty", method: http.MethodPost, path: "/api/v1/posts/" + id + "/comments", body: `{}`, want: http.StatusBadRequest},
		{name: "toggle like", method: http.MethodPost, path: "/api/v1/posts/" + id + "/like?entity_type=post", want: http.StatusOK},
		{name: "toggle like invalid id", method: http.MethodPost, path: "/api/v1/posts/not-a-uuid/like", want: http.StatusBadRequest},
		{name: "list notifications", method: http.MethodGet, path: "/api/v1/notifications", want: http.StatusInternalServerError},
		{name: "mark notification read", method: http.MethodPut, path: "/api/v1/notifications/" + id + "/read", want: http.StatusInternalServerError},
		{name: "mark notification read invalid id", method: http.MethodPut, path: "/api/v1/notifications/not-a-uuid/read", want: http.StatusBadRequest},
		{name: "send notification", method: http.MethodPost, path: "/api/v1/notifications/send", body: `{"type":"order","title":"t","message":"m"}`, want: http.StatusCreated},
		{name: "send notification missing type", method: http.MethodPost, path: "/api/v1/notifications/send", body: `{}`, want: http.StatusBadRequest},
		{name: "list templates", method: http.MethodGet, path: "/api/v1/notifications/templates", want: http.StatusOK},
		{name: "list preferences", method: http.MethodGet, path: "/api/v1/notifications/preferences", want: http.StatusOK},
		{name: "update preference", method: http.MethodPut, path: "/api/v1/notifications/preferences", body: `{"type":"order"}`, want: http.StatusOK},
		{name: "update preference bad json", method: http.MethodPut, path: "/api/v1/notifications/preferences", body: `{`, want: http.StatusBadRequest},
		{name: "unread count", method: http.MethodGet, path: "/api/v1/notifications/unread-count", want: http.StatusOK},
		{name: "list badges", method: http.MethodGet, path: "/api/v1/badges", want: http.StatusOK},
		{name: "list user badges", method: http.MethodGet, path: "/api/v1/badges/user", want: http.StatusOK},
		{name: "award badge not found", method: http.MethodPost, path: "/api/v1/badges/" + id + "/award", want: http.StatusInternalServerError},
		{name: "award badge invalid id", method: http.MethodPost, path: "/api/v1/badges/not-a-uuid/award", want: http.StatusBadRequest},
		{name: "update badge progress not found", method: http.MethodPost, path: "/api/v1/badges/" + id + "/progress", body: `{"progress":5}`, want: http.StatusInternalServerError},
		{name: "update badge progress invalid id", method: http.MethodPost, path: "/api/v1/badges/not-a-uuid/progress", body: `{"progress":5}`, want: http.StatusBadRequest},
		{name: "get leaderboard", method: http.MethodGet, path: "/api/v1/leaderboard", want: http.StatusOK},
		{name: "compute leaderboard", method: http.MethodPost, path: "/api/v1/leaderboard/compute?period=daily&category=reviews&limit=5", want: http.StatusOK},
		{name: "compute leaderboard invalid limit", method: http.MethodPost, path: "/api/v1/leaderboard/compute?limit=abc", want: http.StatusBadRequest},
		{name: "create referral", method: http.MethodPost, path: "/api/v1/referrals", body: `{"code":"ABC","reward_type":"credit","reward_value":"10"}`, want: http.StatusCreated},
		{name: "create referral bad json", method: http.MethodPost, path: "/api/v1/referrals", body: `{`, want: http.StatusBadRequest},
		{name: "get referral by code", method: http.MethodGet, path: "/api/v1/referrals/code/ABC", want: http.StatusInternalServerError},
		{name: "apply referral invalid code", method: http.MethodPost, path: "/api/v1/referrals/apply", body: `{"code":"ABC"}`, want: http.StatusBadRequest},
		{name: "apply referral missing code", method: http.MethodPost, path: "/api/v1/referrals/apply", body: `{}`, want: http.StatusBadRequest},
		{name: "complete referral not found", method: http.MethodPost, path: "/api/v1/referrals/complete", body: `{"order_id":"o"}`, want: http.StatusBadRequest},
		{name: "list referrals", method: http.MethodGet, path: "/api/v1/referrals/list", want: http.StatusOK},
		{name: "list referral rewards", method: http.MethodGet, path: "/api/v1/referrals/rewards", want: http.StatusOK},
		{name: "moderation list", method: http.MethodGet, path: "/api/v1/reviews/moderation", want: http.StatusOK},
		{name: "moderate review", method: http.MethodPut, path: "/api/v1/reviews/moderate/" + id, body: `{"status":"approved"}`, want: http.StatusOK},
		{name: "moderate review invalid id", method: http.MethodPut, path: "/api/v1/reviews/moderate/not-a-uuid", body: `{"status":"approved"}`, want: http.StatusBadRequest},
		{name: "moderate review invalid status", method: http.MethodPut, path: "/api/v1/reviews/moderate/" + id, body: `{"status":"bogus"}`, want: http.StatusBadRequest},
		{name: "post review reply", method: http.MethodPost, path: "/api/v1/reviews/replies/" + id, body: `{"content":"reply"}`, want: http.StatusCreated},
		{name: "post review reply empty", method: http.MethodPost, path: "/api/v1/reviews/replies/" + id, body: `{}`, want: http.StatusBadRequest},
		{name: "mark review helpful", method: http.MethodPost, path: "/api/v1/reviews/helpful/" + id, want: http.StatusOK},
		{name: "mark review helpful invalid id", method: http.MethodPost, path: "/api/v1/reviews/helpful/not-a-uuid", want: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := env.do(t, tt.method, tt.path, env.token, tt.body)
			assert.Equal(t, tt.want, w.Code, "body: %s", w.Body.String())
		})
	}
}

func TestUnauthorizedRoutes(t *testing.T) {
	env := newTestEnv(t)
	id := uuid.New().String()

	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "create review", method: http.MethodPost, path: "/api/v1/reviews", body: `{}`},
		{name: "create post", method: http.MethodPost, path: "/api/v1/posts", body: `{}`},
		{name: "get feed", method: http.MethodGet, path: "/api/v1/posts/feed"},
		{name: "get post", method: http.MethodGet, path: "/api/v1/posts/" + id},
		{name: "create comment", method: http.MethodPost, path: "/api/v1/posts/" + id + "/comments", body: `{}`},
		{name: "toggle like", method: http.MethodPost, path: "/api/v1/posts/" + id + "/like"},
		{name: "list notifications", method: http.MethodGet, path: "/api/v1/notifications"},
		{name: "mark read", method: http.MethodPut, path: "/api/v1/notifications/" + id + "/read"},
		{name: "send notification", method: http.MethodPost, path: "/api/v1/notifications/send", body: `{"type":"order"}`},
		{name: "list templates", method: http.MethodGet, path: "/api/v1/notifications/templates"},
		{name: "list preferences", method: http.MethodGet, path: "/api/v1/notifications/preferences"},
		{name: "update preference", method: http.MethodPut, path: "/api/v1/notifications/preferences", body: `{}`},
		{name: "unread count", method: http.MethodGet, path: "/api/v1/notifications/unread-count"},
		{name: "list badges", method: http.MethodGet, path: "/api/v1/badges"},
		{name: "user badges", method: http.MethodGet, path: "/api/v1/badges/user"},
		{name: "award badge", method: http.MethodPost, path: "/api/v1/badges/" + id + "/award"},
		{name: "badge progress", method: http.MethodPost, path: "/api/v1/badges/" + id + "/progress", body: `{}`},
		{name: "leaderboard", method: http.MethodGet, path: "/api/v1/leaderboard"},
		{name: "compute leaderboard", method: http.MethodPost, path: "/api/v1/leaderboard/compute"},
		{name: "create referral", method: http.MethodPost, path: "/api/v1/referrals", body: `{}`},
		{name: "referral by code", method: http.MethodGet, path: "/api/v1/referrals/code/ABC"},
		{name: "apply referral", method: http.MethodPost, path: "/api/v1/referrals/apply", body: `{}`},
		{name: "complete referral", method: http.MethodPost, path: "/api/v1/referrals/complete", body: `{}`},
		{name: "list referrals", method: http.MethodGet, path: "/api/v1/referrals/list"},
		{name: "referral rewards", method: http.MethodGet, path: "/api/v1/referrals/rewards"},
		{name: "moderation list", method: http.MethodGet, path: "/api/v1/reviews/moderation"},
		{name: "moderate review", method: http.MethodPut, path: "/api/v1/reviews/moderate/" + id, body: `{}`},
		{name: "review reply", method: http.MethodPost, path: "/api/v1/reviews/replies/" + id, body: `{}`},
		{name: "helpful", method: http.MethodPost, path: "/api/v1/reviews/helpful/" + id},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := env.do(t, tt.method, tt.path, "", tt.body)
			assert.Equal(t, http.StatusUnauthorized, w.Code)
		})
	}
}

func TestInvalidToken(t *testing.T) {
	env := newTestEnv(t)
	w := env.do(t, http.MethodGet, "/api/v1/posts/feed", "not-a-valid-token", "")
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	// A malformed Authorization header is also rejected.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/posts/feed", nil)
	req.Header.Set("Authorization", "Token abc")
	rec := httptest.NewRecorder()
	env.router.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestHandlerUnauthorizedBranches(t *testing.T) {
	env := newTestEnv(t)
	id := uuid.New().String()

	handlers := map[string]func(c *gin.Context){
		"PostReviewReply":         env.handler.PostReviewReply,
		"CreateComment":           env.handler.CreateComment,
		"ToggleLike":              env.handler.ToggleLike,
		"ListPreferences":         env.handler.ListPreferences,
		"UpdatePreference":        env.handler.UpdatePreference,
		"CountUnreadNotifications": env.handler.CountUnreadNotifications,
		"AwardBadge":              env.handler.AwardBadge,
		"UpdateBadgeProgress":     env.handler.UpdateBadgeProgress,
		"ApplyReferral":           env.handler.ApplyReferral,
		"CompleteReferral":        env.handler.CompleteReferral,
		"ListReferrals":           env.handler.ListReferrals,
		"ListReferralRewards":     env.handler.ListReferralRewards,
	}

	for name, fn := range handlers {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
			c.Params = gin.Params{{Key: "id", Value: id}}
			fn(c)
			assert.Equal(t, http.StatusUnauthorized, w.Code)
		})
	}
}

func TestCurrentUserID(t *testing.T) {
	env := newTestEnv(t)

	tests := []struct {
		name   string
		claims interface{}
		set    bool
		wantOK bool
	}{
		{name: "missing claims", set: false, wantOK: false},
		{name: "wrong type", set: true, claims: "not-claims", wantOK: false},
		{name: "nil claims", set: true, claims: (*auth.Claims)(nil), wantOK: false},
		{name: "invalid uuid", set: true, claims: &auth.Claims{UserID: "not-a-uuid"}, wantOK: false},
		{name: "valid claims", set: true, claims: &auth.Claims{UserID: env.userID.String()}, wantOK: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.set {
				c.Set("claims", tt.claims)
			}
			got, ok := env.handler.currentUserID(c)
			assert.Equal(t, tt.wantOK, ok)
			if tt.wantOK {
				assert.Equal(t, env.userID, got)
			}
		})
	}
}

func TestGetPostNotFoundBranchIsUnreachable(t *testing.T) {
	// The repository maps pgx.ErrNoRows to an error, so the handler returns 500
	// rather than 404. This documents the reachable behaviour.
	env := newTestEnv(t)
	w := env.do(t, http.MethodGet, "/api/v1/posts/"+uuid.New().String(), env.token, "")
	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var payload map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &payload))
	assert.Contains(t, payload, "error")
}

func TestSendNotificationUsesCurrentUser(t *testing.T) {
	env := newTestEnv(t)
	w := env.do(t, http.MethodPost, "/api/v1/notifications/send", env.token, `{"type":"order","title":"t","message":"m"}`)
	require.Equal(t, http.StatusCreated, w.Code)

	var notification model.Notification
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &notification))
	assert.Equal(t, env.userID, notification.UserID)
	assert.Equal(t, "order", notification.Type)
}

func TestHandlerRepositoryErrors(t *testing.T) {
	env := newTestEnvWithDB(t, newFailingPool(t))
	id := uuid.New().String()

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		token  string
		want   int
	}{
		{name: "list reviews by entity", method: http.MethodGet, path: "/api/v1/reviews/entity/restaurant/" + id, want: http.StatusInternalServerError},
		{name: "list review replies", method: http.MethodGet, path: "/api/v1/reviews/replies/" + id, want: http.StatusInternalServerError},
		{name: "create review", method: http.MethodPost, path: "/api/v1/reviews", body: `{"entity_type":"restaurant","entity_id":"` + id + `","rating":4.5}`, token: env.token, want: http.StatusInternalServerError},
		{name: "create post", method: http.MethodPost, path: "/api/v1/posts", body: `{"content":"hello"}`, token: env.token, want: http.StatusInternalServerError},
		{name: "get feed", method: http.MethodGet, path: "/api/v1/posts/feed", token: env.token, want: http.StatusInternalServerError},
		{name: "get post", method: http.MethodGet, path: "/api/v1/posts/" + id, token: env.token, want: http.StatusInternalServerError},
		{name: "create comment", method: http.MethodPost, path: "/api/v1/posts/" + id + "/comments", body: `{"content":"nice"}`, token: env.token, want: http.StatusInternalServerError},
		{name: "toggle like", method: http.MethodPost, path: "/api/v1/posts/" + id + "/like", token: env.token, want: http.StatusInternalServerError},
		{name: "list notifications", method: http.MethodGet, path: "/api/v1/notifications", token: env.token, want: http.StatusInternalServerError},
		{name: "mark read", method: http.MethodPut, path: "/api/v1/notifications/" + id + "/read", token: env.token, want: http.StatusInternalServerError},
		{name: "send notification", method: http.MethodPost, path: "/api/v1/notifications/send", body: `{"type":"order"}`, token: env.token, want: http.StatusInternalServerError},
		{name: "list templates", method: http.MethodGet, path: "/api/v1/notifications/templates", token: env.token, want: http.StatusInternalServerError},
		{name: "list preferences", method: http.MethodGet, path: "/api/v1/notifications/preferences", token: env.token, want: http.StatusInternalServerError},
		{name: "update preference", method: http.MethodPut, path: "/api/v1/notifications/preferences", body: `{"type":"order"}`, token: env.token, want: http.StatusInternalServerError},
		{name: "unread count", method: http.MethodGet, path: "/api/v1/notifications/unread-count", token: env.token, want: http.StatusInternalServerError},
		{name: "list badges", method: http.MethodGet, path: "/api/v1/badges", token: env.token, want: http.StatusInternalServerError},
		{name: "user badges", method: http.MethodGet, path: "/api/v1/badges/user", token: env.token, want: http.StatusInternalServerError},
		{name: "award badge", method: http.MethodPost, path: "/api/v1/badges/" + id + "/award", token: env.token, want: http.StatusInternalServerError},
		{name: "badge progress", method: http.MethodPost, path: "/api/v1/badges/" + id + "/progress", body: `{"progress":5}`, token: env.token, want: http.StatusInternalServerError},
		{name: "leaderboard", method: http.MethodGet, path: "/api/v1/leaderboard", token: env.token, want: http.StatusInternalServerError},
		{name: "compute leaderboard", method: http.MethodPost, path: "/api/v1/leaderboard/compute", token: env.token, want: http.StatusInternalServerError},
		{name: "create referral", method: http.MethodPost, path: "/api/v1/referrals", body: `{"code":"ABC"}`, token: env.token, want: http.StatusInternalServerError},
		{name: "referral by code", method: http.MethodGet, path: "/api/v1/referrals/code/ABC", token: env.token, want: http.StatusInternalServerError},
		{name: "list referrals", method: http.MethodGet, path: "/api/v1/referrals/list", token: env.token, want: http.StatusInternalServerError},
		{name: "referral rewards", method: http.MethodGet, path: "/api/v1/referrals/rewards", token: env.token, want: http.StatusInternalServerError},
		{name: "moderation list", method: http.MethodGet, path: "/api/v1/reviews/moderation", token: env.token, want: http.StatusInternalServerError},
		{name: "moderate review", method: http.MethodPut, path: "/api/v1/reviews/moderate/" + id, body: `{"status":"approved"}`, token: env.token, want: http.StatusInternalServerError},
		{name: "review reply", method: http.MethodPost, path: "/api/v1/reviews/replies/" + id, body: `{"content":"reply"}`, token: env.token, want: http.StatusInternalServerError},
		{name: "helpful", method: http.MethodPost, path: "/api/v1/reviews/helpful/" + id, token: env.token, want: http.StatusInternalServerError},
		// Apply/complete map any service failure to 400 by design.
		{name: "apply referral", method: http.MethodPost, path: "/api/v1/referrals/apply", body: `{"code":"ABC"}`, token: env.token, want: http.StatusBadRequest},
		{name: "complete referral", method: http.MethodPost, path: "/api/v1/referrals/complete", body: `{"order_id":"o"}`, token: env.token, want: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := env.do(t, tt.method, tt.path, tt.token, tt.body)
			assert.Equal(t, tt.want, w.Code, "body: %s", w.Body.String())
		})
	}
}