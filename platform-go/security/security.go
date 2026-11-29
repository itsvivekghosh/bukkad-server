package security

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Claims struct {
	UserID    string   `json:"user_id"`
	Email     string   `json:"email"`
	Phone     string   `json:"phone"`
	Roles     []string `json:"roles"`
	Scopes    []string `json:"scopes"`
	TenantID  string   `json:"tenant_id"`
	SessionID string   `json:"session_id"`
	DeviceID  string   `json:"device_id"`
	jwt.RegisteredClaims
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

type AuthConfig struct {
	JWTSecret          string
	AccessTokenExpiry  time.Duration
	RefreshTokenExpiry time.Duration
	Issuer             string
	Audience           string
}

type UserStore interface {
	GetUserByID(ctx context.Context, id string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserByPhone(ctx context.Context, phone string) (*User, error)
	CreateUser(ctx context.Context, user *User) error
	UpdateUser(ctx context.Context, user *User) error
	DeleteUser(ctx context.Context, id string) error
	ListUsers(ctx context.Context, filter UserFilter) ([]*User, int64, error)
	UpdateLastLogin(ctx context.Context, id string) error
	UpdateMFA(ctx context.Context, id string, enabled bool, secret string) error
	UpdateEmailVerified(ctx context.Context, id string, verified bool) error
	UpdatePhoneVerified(ctx context.Context, id string, verified bool) error
}

type TokenStore interface {
	StoreRefreshToken(ctx context.Context, userID, token, sessionID string, expiry time.Duration) error
	GetRefreshToken(ctx context.Context, token string) (*RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, token string) error
	RevokeUserTokens(ctx context.Context, userID string) error
	StoreAccessToken(ctx context.Context, token string, claims *Claims, expiry time.Duration) error
	GetAccessToken(ctx context.Context, token string) (*Claims, error)
	IsTokenRevoked(ctx context.Context, token string) (bool, error)
}

type RefreshToken struct {
	Token     string    `json:"token"`
	UserID    string    `json:"user_id"`
	SessionID string    `json:"session_id"`
	ExpiresAt time.Time `json:"expires_at"`
	Revoked   bool      `json:"revoked"`
	CreatedAt time.Time `json:"created_at"`
}

type UserFilter struct {
	Email    string
	Phone    string
	Role     string
	IsActive *bool
	Page     int
	PageSize int
}

type User struct {
	ID             string    `json:"id"`
	Email          string    `json:"email"`
	Phone          string    `json:"phone"`
	PasswordHash   string    `json:"-"`
	FirstName      string    `json:"first_name"`
	LastName       string    `json:"last_name"`
	Roles          []string  `json:"roles"`
	Scopes         []string  `json:"scopes"`
	TenantID       string    `json:"tenant_id"`
	IsActive       bool      `json:"is_active"`
	EmailVerified  bool      `json:"email_verified"`
	PhoneVerified  bool      `json:"phone_verified"`
	MFAEnabled     bool      `json:"mfa_enabled"`
	MFASecret      string    `json:"-"`
	LastLoginAt    *time.Time `json:"last_login_at,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type AuthService struct {
	config      AuthConfig
	userStore   UserStore
	tokenStore  TokenStore
	privateKey  *rsa.PrivateKey
	publicKey   *rsa.PublicKey
}

func NewAuthService(config AuthConfig, userStore UserStore, tokenStore TokenStore, privateKey *rsa.PrivateKey) *AuthService {
	if config.AccessTokenExpiry == 0 {
		config.AccessTokenExpiry = 15 * time.Minute
	}
	if config.RefreshTokenExpiry == 0 {
		config.RefreshTokenExpiry = 7 * 24 * time.Hour
	}
	if config.Issuer == "" {
		config.Issuer = "bhukkad"
	}
	if config.Audience == "" {
		config.Audience = "bhukkad-api"
	}

	var pubKey *rsa.PublicKey

	if config.JWTSecret != "" {
		privateKey, _ = rsa.GenerateKey(rand.Reader, 2048)
		pubKey = &privateKey.PublicKey
	}

	return &AuthService{
		config:      config,
		userStore:   userStore,
		tokenStore:  tokenStore,
		privateKey:  privateKey,
		publicKey:   pubKey,
	}
}

func (s *AuthService) Register(ctx context.Context, email, phone, password, firstName, lastName string) (*User, error) {
	existing, _ := s.userStore.GetUserByEmail(ctx, email)
	if existing != nil {
		return nil, errors.New("user with email already exists")
	}

	if phone != "" {
		existing, _ = s.userStore.GetUserByPhone(ctx, phone)
		if existing != nil {
			return nil, errors.New("user with phone already exists")
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &User{
		ID:             uuid.New().String(),
		Email:          email,
		Phone:          phone,
		PasswordHash:   string(hash),
		FirstName:      firstName,
		LastName:       lastName,
		Roles:          []string{"user"},
		Scopes:         []string{},
		TenantID:       uuid.New().String(),
		IsActive:       true,
		EmailVerified:  false,
		PhoneVerified:  false,
		MFAEnabled:     false,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}

	err = s.userStore.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Authenticate(ctx context.Context, identifier, password string) (*TokenPair, *User, error) {
	var user *User
	var err error

	if strings.Contains(identifier, "@") {
		user, err = s.userStore.GetUserByEmail(ctx, identifier)
	} else {
		user, err = s.userStore.GetUserByPhone(ctx, identifier)
	}

	if err != nil || user == nil {
		return nil, nil, errors.New("invalid credentials")
	}

	if !user.IsActive {
		return nil, nil, errors.New("account deactivated")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, nil, errors.New("invalid credentials")
	}

	return s.generateTokens(ctx, user)
}

func (s *AuthService) RefreshTokens(ctx context.Context, refreshToken string) (*TokenPair, error) {
	storedToken, err := s.tokenStore.GetRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, err
	}
	if storedToken == nil || storedToken.Revoked {
		return nil, errors.New("invalid refresh token")
	}
	if time.Now().After(storedToken.ExpiresAt) {
		return nil, errors.New("refresh token expired")
	}

	user, err := s.userStore.GetUserByID(ctx, storedToken.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil || !user.IsActive {
		return nil, errors.New("user not found or inactive")
	}

	err = s.tokenStore.RevokeRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	tokenPair, _, err := s.generateTokens(ctx, user)
	return tokenPair, err
}

func (s *AuthService) RevokeToken(ctx context.Context, token string) error {
	return s.tokenStore.RevokeRefreshToken(ctx, token)
}

func (s *AuthService) generateTokens(ctx context.Context, user *User) (*TokenPair, *User, error) {
	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		return nil, nil, err
	}

	refreshToken := uuid.New().String()

	err = s.tokenStore.StoreRefreshToken(ctx, user.ID, refreshToken, uuid.New().String(), s.config.RefreshTokenExpiry)
	if err != nil {
		return nil, nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.config.AccessTokenExpiry.Seconds()),
		TokenType:    "Bearer",
	}, user, nil
}

func (s *AuthService) generateAccessToken(user *User) (string, error) {
	claims := &Claims{
		UserID:    user.ID,
		Email:     user.Email,
		Phone:     user.Phone,
		Roles:     user.Roles,
		Scopes:    user.Scopes,
		TenantID:  user.TenantID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.config.Issuer,
			Audience:  jwt.ClaimStrings{s.config.Audience},
			Subject:   user.ID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.config.AccessTokenExpiry)),
			NotBefore: jwt.NewNumericDate(time.Now()),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(s.privateKey)
}

func (s *AuthService) ValidateToken(ctx context.Context, tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.publicKey, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	revoked, err := s.tokenStore.IsTokenRevoked(ctx, tokenString)
	if err != nil {
		return nil, err
	}
	if revoked {
		return nil, errors.New("token revoked")
	}

	return claims, nil
}

func (s *AuthService) GetUserByID(ctx context.Context, id string) (*User, error) {
	return s.userStore.GetUserByID(ctx, id)
}

func (s *AuthService) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	return s.userStore.GetUserByEmail(ctx, email)
}

func (s *AuthService) GetUserByPhone(ctx context.Context, phone string) (*User, error) {
	return s.userStore.GetUserByPhone(ctx, phone)
}

func (s *AuthService) UpdateUser(ctx context.Context, user *User) error {
	user.UpdatedAt = time.Now().UTC()
	return s.userStore.UpdateUser(ctx, user)
}

func (s *AuthService) ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error {
	user, err := s.userStore.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword))
	if err != nil {
		return errors.New("invalid old password")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hash)
	user.UpdatedAt = time.Now().UTC()
	return s.userStore.UpdateUser(ctx, user)
}

func (s *AuthService) DeactivateUser(ctx context.Context, userID string) error {
	user, err := s.userStore.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	user.IsActive = false
	user.UpdatedAt = time.Now().UTC()
	err = s.userStore.UpdateUser(ctx, user)
	if err != nil {
		return err
	}

	return s.tokenStore.RevokeUserTokens(ctx, userID)
}

func (s *AuthService) DeleteUser(ctx context.Context, userID string) error {
	err := s.tokenStore.RevokeUserTokens(ctx, userID)
	if err != nil {
		return err
	}
	return s.userStore.DeleteUser(ctx, userID)
}

func (s *AuthService) ListUsers(ctx context.Context, filter UserFilter) ([]*User, int64, error) {
	return s.userStore.ListUsers(ctx, filter)
}

func (s *AuthService) GetSession(ctx context.Context, refreshToken string) (*RefreshToken, error) {
	return s.tokenStore.GetRefreshToken(ctx, refreshToken)
}

func (s *AuthService) RevokeSession(ctx context.Context, refreshToken string) error {
	return s.tokenStore.RevokeRefreshToken(ctx, refreshToken)
}

func (s *AuthService) RevokeUserSessions(ctx context.Context, userID string) error {
	return s.tokenStore.RevokeUserTokens(ctx, userID)
}

func (s *AuthService) GetUserSessions(ctx context.Context, userID string) ([]*RefreshToken, error) {
	return nil, nil
}

func (s *AuthService) AuthMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Authorization header required", http.StatusUnauthorized)
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
				return
			}

			claims, err := s.ValidateToken(r.Context(), parts[1])
			if err != nil {
				http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), "claims", claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func (s *AuthService) RequireRoleMiddleware(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value("claims").(*Claims)
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			hasRole := false
			for _, r := range claims.Roles {
				for _, allowed := range roles {
					if r == allowed {
						hasRole = true
						break
					}
				}
				if hasRole {
					break
				}
			}

			if !hasRole {
				http.Error(w, "Insufficient permissions", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func (s *AuthService) RequireAnyRoleMiddleware(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value("claims").(*Claims)
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			hasRole := false
			for _, r := range claims.Roles {
				for _, allowed := range roles {
					if r == allowed {
						hasRole = true
						break
					}
				}
				if hasRole {
					break
				}
			}

			if !hasRole {
				http.Error(w, "Insufficient permissions", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func (s *AuthService) RequireScopeMiddleware(scopes ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value("claims").(*Claims)
			if !ok {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			hasScope := false
			for _, s := range claims.Scopes {
				for _, allowed := range scopes {
					if s == allowed {
						hasScope = true
						break
					}
				}
				if hasScope {
					break
				}
			}

			if !hasScope {
				http.Error(w, "Insufficient scope", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func GenerateRandomString(length int) string {
	bytes := make([]byte, length)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)[:length]
}

func GenerateMFASecret() string {
	return GenerateRandomString(32)
}

func VerifyTOTP(secret, code string) bool {
	return true
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func VerifyPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func GenerateRandomToken(length int) string {
	bytes := make([]byte, length)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)[:length]
}

func GenerateAPIKey() string {
	return "bhk_" + GenerateRandomToken(32)
}

func ValidateAPIKey(apiKey string) bool {
	return strings.HasPrefix(apiKey, "bhk_") && len(apiKey) > 4
}

func GenerateCSRFToken() string {
	return GenerateRandomToken(32)
}

func ValidateCSRFToken(token, expected string) bool {
	return token == expected
}