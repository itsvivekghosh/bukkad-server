package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"
)

// ============================================================================
// Errors
// ============================================================================

var (
	ErrInvalidToken        = errors.New("invalid token")
	ErrTokenExpired        = errors.New("token expired")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrUserNotFound        = errors.New("user not found")
	ErrUserExists          = errors.New("user already exists")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrTokenRevoked        = errors.New("token revoked")
	ErrInsufficientScope   = errors.New("insufficient scope")
	ErrInvalidRole         = errors.New("invalid role")
)

// ============================================================================
// Types
// ============================================================================

// Claims represents JWT claims
type Claims struct {
	UserID    string   `json:"user_id"`
	Email     string   `json:"email,omitempty"`
	Roles     []string `json:"roles,omitempty"`
	Scopes    []string `json:"scopes,omitempty"`
	TenantID  string   `json:"tenant_id,omitempty"`
	SessionID string   `json:"session_id,omitempty"`
	jwt.RegisteredClaims
}

// TokenPair represents access and refresh tokens
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

// User represents a user
type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone,omitempty"`
	PasswordHash string    `json:"-"`
	FirstName    string    `json:"first_name,omitempty"`
	LastName     string    `json:"last_name,omitempty"`
	Roles        []string  `json:"roles,omitempty"`
	Scopes       []string  `json:"scopes,omitempty"`
	TenantID     string    `json:"tenant_id,omitempty"`
	IsActive     bool      `json:"is_active"`
	EmailVerified bool     `json:"email_verified"`
	PhoneVerified bool     `json:"phone_verified"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
}

// OAuth2Provider represents an OAuth2 provider configuration
type OAuth2Provider struct {
	Name         string
	Config       *oauth2.Config
	UserInfoURL  string
	Scopes       []string
}

// AuthConfig holds authentication configuration
type AuthConfig struct {
	JWTSecret              string
	JWTExpiry              time.Duration
	RefreshExpiry          time.Duration
	Issuer                 string
	Audience               []string
	BCryptCost             int
	EnableRefreshRotation  bool
	RefreshTokenReuseInterval time.Duration
	// RS256 Support
	RS256PrivateKey        string        // PEM-encoded RSA private key
	RS256PublicKey         string        // PEM-encoded RSA public key
	RS256KeyID             string        // Key ID for JWK header
	// Password hashing
	Argon2idEnabled        bool          // Use Argon2id instead of bcrypt
	Argon2idTime           uint32        // Number of iterations
	Argon2idMemory         uint32        // Memory in KB
	Argon2idThreads        uint8         // Number of threads
	Argon2idKeyLength      uint32        // Key length in bytes
}

// DefaultAuthConfig returns default auth configuration
func DefaultAuthConfig() AuthConfig {
	return AuthConfig{
		JWTExpiry:        15 * time.Minute,
		RefreshExpiry:    168 * time.Hour, // 7 days
		Issuer:           "bhukkad",
		Audience:         []string{"bhukkad-api"},
		BCryptCost:       12,
		EnableRefreshRotation: true,
		RefreshTokenReuseInterval: 10 * time.Second,
		RS256KeyID:             "default",
		Argon2idEnabled:        false, // Default to bcrypt for backward compatibility
		Argon2idTime:           3,
		Argon2idMemory:         64 * 1024, // 64 MB
		Argon2idThreads:        4,
		Argon2idKeyLength:      32,
	}
}

// ============================================================================
// Auth Service
// ============================================================================

// UserStore defines the interface for user storage
type UserStore interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserByID(ctx context.Context, id string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserByPhone(ctx context.Context, phone string) (*User, error)
	UpdateUser(ctx context.Context, user *User) error
	DeleteUser(ctx context.Context, id string) error
	ListUsers(ctx context.Context, filter UserFilter) ([]*User, int64, error)
}

// UserFilter represents user query filters
type UserFilter struct {
	Email     string
	Phone     string
	Roles     []string
	TenantID  string
	IsActive  *bool
	Page      int
	PageSize  int
	SortBy    string
	SortOrder string
}

// TokenStore defines the interface for token storage
type TokenStore interface {
	StoreRefreshToken(ctx context.Context, userID, token, sessionID string, expiry time.Duration) error
	GetRefreshToken(ctx context.Context, token string) (*RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, token string) error
	RevokeUserTokens(ctx context.Context, userID string) error
	IsTokenRevoked(ctx context.Context, token string) (bool, error)
	StoreAccessToken(ctx context.Context, token string, claims *Claims, expiry time.Duration) error
	GetAccessToken(ctx context.Context, token string) (*Claims, error)
}

// RefreshToken represents a refresh token
type RefreshToken struct {
	Token     string    `json:"token"`
	UserID    string    `json:"user_id"`
	SessionID string    `json:"session_id"`
	Expiry    time.Time `json:"expiry"`
	Revoked   bool      `json:"revoked"`
	CreatedAt time.Time `json:"created_at"`
}

// AuthService provides authentication and authorization services
type AuthService struct {
	config           AuthConfig
	userStore        UserStore
	tokenStore       TokenStore
	redis            *redis.Client
	oauth2Providers  map[string]*OAuth2Provider
	mu               sync.RWMutex
	rsaPrivateKey    *rsa.PrivateKey
	rsaPublicKey     *rsa.PublicKey
}

// NewAuthService creates a new auth service
func NewAuthService(config AuthConfig, userStore UserStore, tokenStore TokenStore, redisClient *redis.Client) *AuthService {
	if config.BCryptCost == 0 {
		config.BCryptCost = 12
	}

	s := &AuthService{
		config:          config,
		userStore:       userStore,
		tokenStore:      tokenStore,
		redis:           redisClient,
		oauth2Providers: make(map[string]*OAuth2Provider),
	}

	// Parse RSA keys if provided for RS256
	if config.RS256PrivateKey != "" {
		privateKey, err := parseRSAPrivateKey(config.RS256PrivateKey)
		if err != nil {
			log.Warn().Err(err).Msg("Failed to parse RSA private key, falling back to HS256")
		} else {
			s.rsaPrivateKey = privateKey
		}
	}
	if config.RS256PublicKey != "" {
		publicKey, err := parseRSAPublicKey(config.RS256PublicKey)
		if err != nil {
			log.Warn().Err(err).Msg("Failed to parse RSA public key")
		} else {
			s.rsaPublicKey = publicKey
		}
	}

	return s
}

// parseRSAPrivateKey parses a PEM-encoded RSA private key
func parseRSAPrivateKey(pemStr string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}
	if block.Type != "RSA PRIVATE KEY" && block.Type != "PRIVATE KEY" {
		return nil, fmt.Errorf("unexpected key type: %s", block.Type)
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		// Try PKCS8
		parsedKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse private key: %w", err)
		}
		rsaKey, ok := parsedKey.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("not an RSA private key")
		}
		return rsaKey, nil
	}
	return key, nil
}

// parseRSAPublicKey parses a PEM-encoded RSA public key
func parseRSAPublicKey(pemStr string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}
	if block.Type != "RSA PUBLIC KEY" && block.Type != "PUBLIC KEY" {
		return nil, fmt.Errorf("unexpected key type: %s", block.Type)
	}
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}
	rsaKey, ok := key.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA public key")
	}
	return rsaKey, nil
}

// RegisterOAuth2Provider registers an OAuth2 provider
func (s *AuthService) RegisterOAuth2Provider(provider *OAuth2Provider) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.oauth2Providers[provider.Name] = provider
}

// GetOAuth2Provider returns an OAuth2 provider by name
func (s *AuthService) GetOAuth2Provider(name string) (*OAuth2Provider, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.oauth2Providers[name]
	return p, ok
}

// ============================================================================
// User Management
// ============================================================================

// Register registers a new user
func (s *AuthService) Register(ctx context.Context, email, phone, password, firstName, lastName string, roles ...string) (*User, error) {
	// Check if user exists
	if existing, _ := s.userStore.GetUserByEmail(ctx, email); existing != nil {
		return nil, ErrUserExists
	}
	if phone != "" {
		if existing, _ := s.userStore.GetUserByPhone(ctx, phone); existing != nil {
			return nil, ErrUserExists
		}
	}

	// Hash password
	hash, err := s.hashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	// Generate user ID
	userID := generateID()

	// Default roles
	if len(roles) == 0 {
		roles = []string{"user"}
	}

	user := &User{
		ID:            userID,
		Email:         email,
		Phone:         phone,
		PasswordHash:  string(hash),
		FirstName:     firstName,
		LastName:      lastName,
		Roles:         roles,
		Scopes:        []string{},
		IsActive:      true,
		EmailVerified: false,
		PhoneVerified: false,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.userStore.CreateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	log.Info().Str("user_id", userID).Str("email", email).Msg("User registered")
	return user, nil
}

// GetUserByID gets a user by ID
func (s *AuthService) GetUserByID(ctx context.Context, id string) (*User, error) {
	return s.userStore.GetUserByID(ctx, id)
}

// GetUserByEmail gets a user by email
func (s *AuthService) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	return s.userStore.GetUserByEmail(ctx, email)
}

// UpdateUser updates a user
func (s *AuthService) UpdateUser(ctx context.Context, user *User) error {
	user.UpdatedAt = time.Now()
	return s.userStore.UpdateUser(ctx, user)
}

// ChangePassword changes a user's password
func (s *AuthService) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error {
	user, err := s.userStore.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := s.verifyPassword(user.PasswordHash, oldPassword); err != nil {
		return ErrInvalidCredentials
	}

	hash, err := s.hashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	user.PasswordHash = string(hash)
	return s.userStore.UpdateUser(ctx, user)
}

// DeactivateUser deactivates a user
func (s *AuthService) DeactivateUser(ctx context.Context, userID string) error {
	user, err := s.userStore.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	user.IsActive = false
	if err := s.userStore.UpdateUser(ctx, user); err != nil {
		return err
	}

	// Revoke all tokens
	return s.tokenStore.RevokeUserTokens(ctx, userID)
}

// ============================================================================
// Authentication
// ============================================================================

// Authenticate authenticates a user with email/phone and password
func (s *AuthService) Authenticate(ctx context.Context, identifier, password string) (*TokenPair, *User, error) {
	var user *User
	var err error

	if strings.Contains(identifier, "@") {
		user, err = s.userStore.GetUserByEmail(ctx, identifier)
	} else {
		user, err = s.userStore.GetUserByPhone(ctx, identifier)
	}

	if err != nil || user == nil {
		return nil, nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, nil, ErrInvalidCredentials
	}

	if err := s.verifyPassword(user.PasswordHash, password); err != nil {
		return nil, nil, ErrInvalidCredentials
	}

	// Generate tokens
	tokens, err := s.generateTokenPair(ctx, user)
	if err != nil {
		return nil, nil, err
	}

	// Update last login
	now := time.Now()
	user.LastLoginAt = &now
	s.userStore.UpdateUser(ctx, user)

	log.Info().Str("user_id", user.ID).Msg("User authenticated")
	return tokens, user, nil
}

// AuthenticateWithOAuth2 authenticates a user with OAuth2
func (s *AuthService) AuthenticateWithOAuth2(ctx context.Context, providerName, code string) (*TokenPair, *User, error) {
	provider, ok := s.GetOAuth2Provider(providerName)
	if !ok {
		return nil, nil, fmt.Errorf("provider not found: %s", providerName)
	}

	// Exchange code for token
	token, err := provider.Config.Exchange(ctx, code)
	if err != nil {
		return nil, nil, fmt.Errorf("exchange code: %w", err)
	}

	// Get user info from provider
	userInfo, err := s.getUserInfoFromProvider(ctx, provider, token)
	if err != nil {
		return nil, nil, fmt.Errorf("get user info: %w", err)
	}

	// Find or create user
	user, err := s.findOrCreateOAuth2User(ctx, providerName, userInfo)
	if err != nil {
		return nil, nil, err
	}

	// Generate tokens
	tokens, err := s.generateTokenPair(ctx, user)
	if err != nil {
		return nil, nil, err
	}

	return tokens, user, nil
}

// generateTokenPair generates access and refresh tokens
func (s *AuthService) generateTokenPair(ctx context.Context, user *User) (*TokenPair, error) {
	sessionID := generateID()
	now := time.Now()
	accessExpiry := now.Add(s.config.JWTExpiry)
	_ = now.Add(s.config.RefreshExpiry)

	// Create access token claims
	claims := &Claims{
		UserID:    user.ID,
		Email:     user.Email,
		Roles:     user.Roles,
		Scopes:    user.Scopes,
		TenantID:  user.TenantID,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID,
			Issuer:    s.config.Issuer,
			Audience:  jwt.ClaimStrings(s.config.Audience),
			ExpiresAt: jwt.NewNumericDate(accessExpiry),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        generateID(),
		},
	}

	// Determine signing method
	var signingMethod jwt.SigningMethod
	var signingKey interface{}

	if s.rsaPrivateKey != nil {
		signingMethod = jwt.SigningMethodRS256
		signingKey = s.rsaPrivateKey
		// Add key ID to claims
		claims.RegisteredClaims.ID = s.config.RS256KeyID
	} else {
		signingMethod = jwt.SigningMethodHS256
		signingKey = []byte(s.config.JWTSecret)
	}

	// Create access token
	accessToken := jwt.NewWithClaims(signingMethod, claims)
	accessTokenString, err := accessToken.SignedString(signingKey)
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}

	// Create refresh token
	refreshToken := generateSecureToken(32)

	// Store refresh token
	if err := s.tokenStore.StoreRefreshToken(ctx, user.ID, refreshToken, sessionID, s.config.RefreshExpiry); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessTokenString,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.config.JWTExpiry.Seconds()),
		TokenType:    "Bearer",
	}, nil
}

// RefreshTokens refreshes access and refresh tokens
func (s *AuthService) RefreshTokens(ctx context.Context, refreshToken string) (*TokenPair, error) {
	// Get stored refresh token
	stored, err := s.tokenStore.GetRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}

	if stored == nil || stored.Revoked || time.Now().After(stored.Expiry) {
		return nil, ErrInvalidRefreshToken
	}

	// Check for token reuse (rotation)
	if s.config.EnableRefreshRotation {
		if err := s.checkTokenReuse(ctx, refreshToken); err != nil {
			// Revoke all tokens for this session
			s.tokenStore.RevokeUserTokens(ctx, stored.UserID)
			return nil, ErrInvalidRefreshToken
		}
	}

	// Get user
	user, err := s.userStore.GetUserByID(ctx, stored.UserID)
	if err != nil || user == nil || !user.IsActive {
		return nil, ErrInvalidRefreshToken
	}

	// Revoke old refresh token
	if err := s.tokenStore.RevokeRefreshToken(ctx, refreshToken); err != nil {
		return nil, fmt.Errorf("revoke old token: %w", err)
	}

	// Generate new token pair
	return s.generateTokenPair(ctx, user)
}

// checkTokenReuse checks if a refresh token has been reused
func (s *AuthService) checkTokenReuse(ctx context.Context, token string) error {
	key := "refresh:reuse:" + token
	exists, err := s.redis.Exists(ctx, key).Result()
	if err != nil {
		return err
	}
	if exists > 0 {
		return ErrInvalidRefreshToken
	}

	// Mark token as used
	return s.redis.Set(ctx, key, "1", s.config.RefreshTokenReuseInterval).Err()
}

// ValidateToken validates an access token
func (s *AuthService) ValidateToken(ctx context.Context, tokenString string) (*Claims, error) {
	// Check if token is revoked
	revoked, err := s.tokenStore.IsTokenRevoked(ctx, tokenString)
	if err != nil {
		return nil, err
	}
	if revoked {
		return nil, ErrTokenRevoked
	}

	// Parse token with support for both HS256 and RS256
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		alg := token.Method.Alg()
		if s.rsaPublicKey != nil && strings.HasPrefix(alg, "RS") {
			return s.rsaPublicKey, nil
		}
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.JWTSecret), nil
	}, jwt.WithIssuer(s.config.Issuer), jwt.WithAudience(s.config.Audience...))

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	// Check if access token is in store (for additional validation)
	if storedClaims, _ := s.tokenStore.GetAccessToken(ctx, tokenString); storedClaims != nil {
		// Token exists in store, valid
		return claims, nil
	}

	return claims, nil
}

// RevokeToken revokes an access token
func (s *AuthService) RevokeToken(ctx context.Context, tokenString string) error {
	return s.tokenStore.RevokeRefreshToken(ctx, tokenString)
}

// RevokeUserTokens revokes all tokens for a user
func (s *AuthService) RevokeUserTokens(ctx context.Context, userID string) error {
	return s.tokenStore.RevokeUserTokens(ctx, userID)
}

// ============================================================================
// Authorization
// ============================================================================

// HasRole checks if user has a role
func (s *AuthService) HasRole(claims *Claims, role string) bool {
	for _, r := range claims.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasAnyRole checks if user has any of the roles
func (s *AuthService) HasAnyRole(claims *Claims, roles ...string) bool {
	roleSet := make(map[string]bool)
	for _, r := range claims.Roles {
		roleSet[r] = true
	}
	for _, r := range roles {
		if roleSet[r] {
			return true
		}
	}
	return false
}

// HasScope checks if user has a scope
func (s *AuthService) HasScope(claims *Claims, scope string) bool {
	for _, s := range claims.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

// HasAnyScope checks if user has any of the scopes
func (s *AuthService) HasAnyScope(claims *Claims, scopes ...string) bool {
	scopeSet := make(map[string]bool)
	for _, s := range claims.Scopes {
		scopeSet[s] = true
	}
	for _, s := range scopes {
		if scopeSet[s] {
			return true
		}
	}
	return false
}

// RequireRole returns a middleware that requires a specific role
func (s *AuthService) RequireRole(role string) func(*Claims) error {
	return func(claims *Claims) error {
		if !s.HasRole(claims, role) {
			return ErrInsufficientScope
		}
		return nil
	}
}

// RequireAnyRole returns a middleware that requires any of the roles
func (s *AuthService) RequireAnyRole(roles ...string) func(*Claims) error {
	return func(claims *Claims) error {
		if !s.HasAnyRole(claims, roles...) {
			return ErrInsufficientScope
		}
		return nil
	}
}

// RequireScope returns a middleware that requires a specific scope
func (s *AuthService) RequireScope(scope string) func(*Claims) error {
	return func(claims *Claims) error {
		if !s.HasScope(claims, scope) {
			return ErrInsufficientScope
		}
		return nil
	}
}

// RequireAnyScope returns a middleware that requires any of the scopes
func (s *AuthService) RequireAnyScope(scopes ...string) func(*Claims) error {
	return func(claims *Claims) error {
		if !s.HasAnyScope(claims, scopes...) {
			return ErrInsufficientScope
		}
		return nil
	}
}

// ============================================================================
// OAuth2 Helpers
// ============================================================================

// getUserInfoFromProvider gets user info from OAuth2 provider
func (s *AuthService) getUserInfoFromProvider(ctx context.Context, provider *OAuth2Provider, token *oauth2.Token) (map[string]interface{}, error) {
	// This would be implemented per provider
	// For now, return a generic structure
	return map[string]interface{}{
		"provider": "oauth2",
	}, nil
}

// findOrCreateOAuth2User finds or creates a user from OAuth2
func (s *AuthService) findOrCreateOAuth2User(ctx context.Context, provider string, userInfo map[string]interface{}) (*User, error) {
	// This would be implemented based on provider
	return nil, fmt.Errorf("not implemented")
}

// ============================================================================
// Utilities
// ============================================================================

func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

func generateSecureToken(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

// ============================================================================
// Middleware Helpers
// ============================================================================

// ContextKey represents a context key
type ContextKey string

const (
	// UserContextKey is the context key for user claims
	UserContextKey ContextKey = "user_claims"
	// TokenContextKey is the context key for token string
	TokenContextKey ContextKey = "token"
)

// GetClaimsFromContext extracts claims from context
func GetClaimsFromContext(ctx context.Context) (*Claims, bool) {
	claims, ok := ctx.Value(UserContextKey).(*Claims)
	return claims, ok
}

// GetTokenFromContext extracts token from context
func GetTokenFromContext(ctx context.Context) (string, bool) {
	token, ok := ctx.Value(TokenContextKey).(string)
	return token, ok
}

// SetClaimsInContext sets claims in context
func SetClaimsInContext(ctx context.Context, claims *Claims) context.Context {
	return context.WithValue(ctx, UserContextKey, claims)
}

// SetTokenInContext sets token in context
func SetTokenInContext(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, TokenContextKey, token)
}

// ============================================================================
// Gin Middleware
// ============================================================================

// AuthMiddleware returns a Gin middleware that validates JWT tokens
func (s *AuthService) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}

		// Extract token from "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			return
		}

		tokenString := parts[1]
		claims, err := s.ValidateToken(c.Request.Context(), tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			return
		}

		// Store claims in context
		c.Request = c.Request.WithContext(SetClaimsInContext(c.Request.Context(), claims))
		c.Set("claims", claims)

		c.Next()
	}
}

// RequireRoleMiddleware returns a Gin middleware that requires a specific role
func (s *AuthService) RequireRoleMiddleware(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, exists := c.Get("claims")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		userClaims := claims.(*Claims)
		if !s.HasRole(userClaims, role) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			return
		}

		c.Next()
	}
}

// RequireAnyRoleMiddleware returns a Gin middleware that requires any of the specified roles
func (s *AuthService) RequireAnyRoleMiddleware(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, exists := c.Get("claims")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		userClaims := claims.(*Claims)
		if !s.HasAnyRole(userClaims, roles...) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			return
		}

		c.Next()
	}
}

// RequireScopeMiddleware returns a Gin middleware that requires a specific scope
func (s *AuthService) RequireScopeMiddleware(scope string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, exists := c.Get("claims")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		userClaims := claims.(*Claims)
		if !s.HasScope(userClaims, scope) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			return
		}

		c.Next()
	}
}

// RequireAnyScopeMiddleware returns a Gin middleware that requires any of the specified scopes
func (s *AuthService) RequireAnyScopeMiddleware(scopes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, exists := c.Get("claims")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		userClaims := claims.(*Claims)
		if !s.HasAnyScope(userClaims, scopes...) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			return
		}

		c.Next()
	}
}

// hashPassword hashes a password using Argon2id or bcrypt based on configuration
func (s *AuthService) hashPassword(password string) (string, error) {
	if s.config.Argon2idEnabled {
		// Argon2id parameters
		salt := make([]byte, 16)
		if _, err := rand.Read(salt); err != nil {
			return "", err
		}

		hash := argon2.IDKey([]byte(password), salt, s.config.Argon2idTime, s.config.Argon2idMemory, s.config.Argon2idThreads, s.config.Argon2idKeyLength)

		// Encode as: $argon2id$v=19$m=65536,t=3,p=4$salt$hash
		b64Salt := base64.RawStdEncoding.EncodeToString(salt)
		b64Hash := base64.RawStdEncoding.EncodeToString(hash)
		return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
			s.config.Argon2idMemory, s.config.Argon2idTime, s.config.Argon2idThreads, b64Salt, b64Hash), nil
	}

	// Fallback to bcrypt
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.config.BCryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// verifyPassword verifies a password against a hash (supports Argon2id and bcrypt)
func (s *AuthService) verifyPassword(hashedPassword, password string) error {
	// Check if it's an Argon2id hash
	if strings.HasPrefix(hashedPassword, "$argon2id$") {
		return s.verifyArgon2id(hashedPassword, password)
	}

	// Otherwise assume bcrypt
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// verifyArgon2id verifies an Argon2id hash
func (s *AuthService) verifyArgon2id(hashedPassword, password string) error {
	// Parse the hash format: $argon2id$v=19$m=65536,t=3,p=4$salt$hash
	parts := strings.Split(hashedPassword, "$")
	if len(parts) != 6 {
		return fmt.Errorf("invalid argon2id hash format")
	}

	// Parse parameters
	var memory, iterations uint32
	var parallelism uint8
	fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism)

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return fmt.Errorf("invalid salt encoding: %w", err)
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return fmt.Errorf("invalid hash encoding: %w", err)
	}

	// Compute hash with provided password
	computedHash := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, uint32(len(expectedHash)))

	// Constant-time comparison
	if subtle.ConstantTimeCompare(computedHash, expectedHash) != 1 {
		return fmt.Errorf("password mismatch")
	}

	return nil
}

// GetRSAPublicKey returns the RSA public key for JWKS
func (s *AuthService) GetRSAPublicKey() *rsa.PublicKey {
	return s.rsaPublicKey
}

// GetRS256KeyID returns the RS256 key ID
func (s *AuthService) GetRS256KeyID() string {
	return s.config.RS256KeyID
}

// GetJWKS returns the JSON Web Key Set for token validation
func (s *AuthService) GetJWKS() map[string]interface{} {
	if s.rsaPublicKey == nil {
		return map[string]interface{}{
			"keys": []interface{}{},
		}
	}

	// Convert RSA public key to JWK format
	n := s.rsaPublicKey.N.Bytes()
	e := big.NewInt(int64(s.rsaPublicKey.E)).Bytes()

	// Base64URL encode without padding
	encodeBase64URL := func(b []byte) string {
		return base64.RawURLEncoding.EncodeToString(b)
	}

	key := map[string]interface{}{
		"kty": "RSA",
		"use": "sig",
		"alg": "RS256",
		"kid": s.config.RS256KeyID,
		"n":   encodeBase64URL(n),
		"e":   encodeBase64URL(e),
	}

	return map[string]interface{}{
		"keys": []interface{}{key},
	}
}