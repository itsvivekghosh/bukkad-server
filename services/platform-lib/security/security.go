package security

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// TokenPrincipal represents the authenticated principal extracted from a JWT.
type TokenPrincipal struct {
	UserID int64  `json:"user_id"`
	Email  string `json:"email,omitempty"`
	Scope  string `json:"scope,omitempty"`
}

// Validator validates platform JWTs (RS256 via public key, or HS256 via shared secret).
type Validator struct {
	publicKey  *rsa.PublicKey
	hmacSecret []byte
	issuer     string
	audience   string
	leeway     time.Duration
	hmacGrace  bool
}

// NewValidator creates a JWT validator from a PEM-encoded RSA public key.
func NewValidator(publicKeyPEM, issuer, audience string) (*Validator, error) {
	pubKey, err := jwt.ParseRSAPublicKeyFromPEM([]byte(publicKeyPEM))
	if err != nil {
		return nil, err
	}
	return &Validator{
		publicKey: pubKey,
		issuer:    issuer,
		audience:  audience,
		leeway:    1 * time.Minute,
	}, nil
}

// NewHS256Validator creates a JWT validator using a shared HMAC secret.
func NewHS256Validator(secret, issuer, audience string) *Validator {
	return &Validator{
		hmacSecret: []byte(secret),
		issuer:     issuer,
		audience:   audience,
		leeway:     1 * time.Minute,
		hmacGrace:  true,
	}
}

// Validate parses and verifies a JWT token, returning the token if valid.
func (v *Validator) Validate(tokenString string) (*jwt.Token, error) {
	keyFunc := func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); ok {
			return v.publicKey, nil
		}
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); ok {
			return v.hmacSecret, nil
		}
		return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
	}

	token, err := jwt.Parse(tokenString, keyFunc,
		jwt.WithIssuer(v.issuer),
		jwt.WithAudience(v.audience),
		jwt.WithLeeway(v.leeway),
	)
	if err != nil {
		return nil, err
	}
	return token, nil
}

// ValidateAndExtract validates a token and returns its claims as a map.
func (v *Validator) ValidateAndExtract(tokenString string) (map[string]interface{}, error) {
	token, err := v.Validate(tokenString)
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

// Subject extracts the subject (user ID) from a validated token string.
func (v *Validator) Subject(tokenString string) (string, error) {
	claims, err := v.ValidateAndExtract(tokenString)
	if err != nil {
		return "", err
	}
	sub, ok := claims["sub"].(string)
	if !ok {
		return "", errors.New("missing or invalid subject claim")
	}
	return sub, nil
}

// Scope extracts the scope/role claim from a validated token string.
func (v *Validator) Scope(tokenString string) (string, error) {
	claims, err := v.ValidateAndExtract(tokenString)
	if err != nil {
		return "", err
	}
	if scope, ok := claims["scope"].(string); ok {
		return scope, nil
	}
	if role, ok := claims["role"].(string); ok {
		return role, nil
	}
	return "", errors.New("missing scope or role claim")
}

// ExtractPrincipal validates a token and extracts a TokenPrincipal.
func (v *Validator) ExtractPrincipal(tokenString string) (*TokenPrincipal, error) {
	claims, err := v.ValidateAndExtract(tokenString)
	if err != nil {
		return nil, err
	}
	subStr, _ := claims["sub"].(string)
	var userID int64
	if subStr != "" {
		if parsed, err := strconv.ParseInt(subStr, 10, 64); err == nil {
			userID = parsed
		}
	}
	email, _ := claims["email"].(string)
	scope, _ := claims["scope"].(string)
	if scope == "" {
		scope, _ = claims["role"].(string)
	}
	return &TokenPrincipal{
		UserID: userID,
		Email:  email,
		Scope:  scope,
	}, nil
}

// ============================================================
// Platform JWT Properties
// ============================================================

// PlatformJwtProperties holds JWT configuration for platform.
type PlatformJwtProperties struct {
	PublicKey      string        `mapstructure:"public-key"`
	PrivateKey     string        `mapstructure:"private-key"`
	Issuer         string        `mapstructure:"issuer"`
	Audience       string        `mapstructure:"audience"`
	TokenExpiry    time.Duration `mapstructure:"token-expiry"`
	RefreshExpiry  time.Duration `mapstructure:"refresh-expiry"`
	Algorithm      string        `mapstructure:"algorithm"`
	ClockSkew      time.Duration `mapstructure:"clock-skew"`
}

func NewPlatformJwtProperties() *PlatformJwtProperties {
	return &PlatformJwtProperties{
		Issuer:        "bhukkad-platform",
		Audience:      "bhukkad-api",
		TokenExpiry:   15 * time.Minute,
		RefreshExpiry: 24 * time.Hour,
		Algorithm:     "RS256",
		ClockSkew:     1 * time.Minute,
	}
}

// ============================================================
// RSA Signing Keys
// ============================================================

// RsaSigningKeys manages RSA key pairs for JWT signing.
type RsaSigningKeys struct {
	mu           sync.RWMutex
	privateKey   *rsa.PrivateKey
	publicKey    *rsa.PublicKey
	keyID        string
	rotationTime time.Time
}

func NewRsaSigningKeys() (*RsaSigningKeys, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	return &RsaSigningKeys{
		privateKey:   privateKey,
		publicKey:    &privateKey.PublicKey,
		keyID:        generateKeyID(),
		rotationTime: time.Now(),
	}, nil
}

func NewRsaSigningKeysFromPEM(privateKeyPEM, publicKeyPEM string) (*RsaSigningKeys, error) {
	privateBlock, _ := pem.Decode([]byte(privateKeyPEM))
	if privateBlock == nil {
		return nil, errors.New("invalid private key PEM")
	}
	privateKey, err := x509.ParsePKCS1PrivateKey(privateBlock.Bytes)
	if err != nil {
		return nil, err
	}

	publicBlock, _ := pem.Decode([]byte(publicKeyPEM))
	if publicBlock == nil {
		return nil, errors.New("invalid public key PEM")
	}
	publicKey, err := x509.ParsePKCS1PublicKey(publicBlock.Bytes)
	if err != nil {
		return nil, err
	}

	return &RsaSigningKeys{
		privateKey:   privateKey,
		publicKey:    publicKey,
		keyID:        generateKeyID(),
		rotationTime: time.Now(),
	}, nil
}

func (k *RsaSigningKeys) GetPrivateKey() *rsa.PrivateKey {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.privateKey
}

func (k *RsaSigningKeys) GetPublicKey() *rsa.PublicKey {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.publicKey
}

func (k *RsaSigningKeys) GetKeyID() string {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.keyID
}

func (k *RsaSigningKeys) Rotate() error {
	k.mu.Lock()
	defer k.mu.Unlock()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}
	k.privateKey = privateKey
	k.publicKey = &privateKey.PublicKey
	k.keyID = generateKeyID()
	k.rotationTime = time.Now()
	return nil
}

func (k *RsaSigningKeys) GetPrivateKeyPEM() string {
	k.mu.RLock()
	defer k.mu.RUnlock()
	der := x509.MarshalPKCS1PrivateKey(k.privateKey)
	block := &pem.Block{Type: "RSA PRIVATE KEY", Bytes: der}
	return string(pem.EncodeToMemory(block))
}

func (k *RsaSigningKeys) GetPublicKeyPEM() string {
	k.mu.RLock()
	defer k.mu.RUnlock()
	der := x509.MarshalPKCS1PublicKey(k.publicKey)
	block := &pem.Block{Type: "RSA PUBLIC KEY", Bytes: der}
	return string(pem.EncodeToMemory(block))
}

func generateKeyID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x", b)[:16]
}

// ============================================================
// Password Service
// ============================================================

// PasswordService handles password hashing and verification.
type PasswordService struct {
	cost int
}

func NewPasswordService() *PasswordService {
	return &PasswordService{cost: bcrypt.DefaultCost}
}

func NewPasswordServiceWithCost(cost int) *PasswordService {
	return &PasswordService{cost: cost}
}

func (s *PasswordService) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.cost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (s *PasswordService) Compare(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// ============================================================
// JwtRevocationService - manages revoked JWT tokens
// ============================================================

type revokedToken struct {
	Token     string
	ExpiresAt time.Time
}

// JwtRevocationService manages revoked JWT tokens.
type JwtRevocationService struct {
	mu      sync.RWMutex
	revoked map[string]*revokedToken
	cleanup *time.Ticker
	stopCh  chan struct{}
}

func NewJwtRevocationService() *JwtRevocationService {
	s := &JwtRevocationService{
		revoked: make(map[string]*revokedToken),
		stopCh:  make(chan struct{}),
	}
	s.cleanup = time.NewTicker(5 * time.Minute)
	go s.runCleanup()
	return s
}

func (s *JwtRevocationService) runCleanup() {
	for {
		select {
		case <-s.cleanup.C:
			s.cleanupExpired()
		case <-s.stopCh:
			return
		}
	}
}

func (s *JwtRevocationService) cleanupExpired() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for k, v := range s.revoked {
		if now.After(v.ExpiresAt) {
			delete(s.revoked, k)
		}
	}
}

func (s *JwtRevocationService) Revoke(token string, expiresAt time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revoked[token] = &revokedToken{
		Token:     token,
		ExpiresAt: expiresAt,
	}
}

func (s *JwtRevocationService) IsRevoked(token string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rt, ok := s.revoked[token]
	if !ok {
		return false
	}
	if time.Now().After(rt.ExpiresAt) {
		return false
	}
	return true
}

func (s *JwtRevocationService) Stop() {
	close(s.stopCh)
	s.cleanup.Stop()
}

// ============================================================
// JwtSecretRotationService - rotates JWT signing secrets
// ============================================================

// JwtSecretRotationService manages JWT secret rotation.
type JwtSecretRotationService struct {
	mu              sync.RWMutex
	currentKeys     *RsaSigningKeys
	previousKeys    []*RsaSigningKeys
	maxKeys         int
	rotationInterval time.Duration
	stopCh          chan struct{}
}

func NewJwtSecretRotationService(initialKeys *RsaSigningKeys, rotationInterval time.Duration, maxKeys int) *JwtSecretRotationService {
	if maxKeys <= 0 {
		maxKeys = 5
	}
	s := &JwtSecretRotationService{
		currentKeys:       initialKeys,
		previousKeys:      make([]*RsaSigningKeys, 0),
		maxKeys:           maxKeys,
		rotationInterval:  rotationInterval,
		stopCh:            make(chan struct{}),
	}
	go s.runRotation()
	return s
}

func (s *JwtSecretRotationService) runRotation() {
	ticker := time.NewTicker(s.rotationInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.rotate()
		case <-s.stopCh:
			return
		}
	}
}

func (s *JwtSecretRotationService) rotate() {
	s.mu.Lock()
	defer s.mu.Unlock()

	newKeys, err := NewRsaSigningKeys()
	if err != nil {
		return
	}
	if s.currentKeys != nil {
		s.previousKeys = append(s.previousKeys, s.currentKeys)
		if len(s.previousKeys) > s.maxKeys {
			s.previousKeys = s.previousKeys[1:]
		}
	}
	s.currentKeys = newKeys
}

func (s *JwtSecretRotationService) GetCurrentKeys() *RsaSigningKeys {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.currentKeys
}

func (s *JwtSecretRotationService) GetAllPublicKeys() []*rsa.PublicKey {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]*rsa.PublicKey, 0, len(s.previousKeys)+1)
	if s.currentKeys != nil {
		keys = append(keys, s.currentKeys.GetPublicKey())
	}
	for _, k := range s.previousKeys {
		keys = append(keys, k.GetPublicKey())
	}
	return keys
}

func (s *JwtSecretRotationService) Stop() {
	close(s.stopCh)
}

// ============================================================
// Platform Jwt Validator - validates JWTs with key rotation
// ============================================================

// PlatformJwtValidator validates JWTs with support for key rotation.
type PlatformJwtValidator struct {
	rotationService *JwtSecretRotationService
	issuer          string
	audience        string
	leeway          time.Duration
}

func NewPlatformJwtValidator(rotationService *JwtSecretRotationService, issuer, audience string, leeway time.Duration) *PlatformJwtValidator {
	return &PlatformJwtValidator{
		rotationService: rotationService,
		issuer:          issuer,
		audience:        audience,
		leeway:          leeway,
	}
}

func (v *PlatformJwtValidator) Validate(tokenString string) (*jwt.Token, error) {
	keys := v.rotationService.GetAllPublicKeys()
	if len(keys) == 0 {
		return nil, errors.New("no public keys available")
	}

	keyFunc := func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return keys[0], nil
	}

	token, err := jwt.Parse(tokenString, keyFunc,
		jwt.WithIssuer(v.issuer),
		jwt.WithAudience(v.audience),
		jwt.WithLeeway(v.leeway),
	)
	if err != nil {
		return nil, err
	}
	return token, nil
}

func (v *PlatformJwtValidator) ExtractPrincipal(tokenString string) (*TokenPrincipal, error) {
	token, err := v.Validate(tokenString)
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	subStr, _ := claims["sub"].(string)
	var userID int64
	if subStr != "" {
		if parsed, err := strconv.ParseInt(subStr, 10, 64); err == nil {
			userID = parsed
		}
	}
	email, _ := claims["email"].(string)
	scope, _ := claims["scope"].(string)
	if scope == "" {
		scope, _ = claims["role"].(string)
	}
	return &TokenPrincipal{
		UserID: userID,
		Email:  email,
		Scope:  scope,
	}, nil
}

// ============================================================
// Principal Guard - guards access to resources
// ============================================================

// PrincipalGuard checks if a principal has access to a resource.
type PrincipalGuard struct{}

func NewPrincipalGuard() *PrincipalGuard {
	return &PrincipalGuard{}
}

func (g *PrincipalGuard) CanAccess(principal *TokenPrincipal, resourceOwnerID int64) bool {
	if principal == nil {
		return false
	}
	if principal.UserID == resourceOwnerID {
		return true
	}
	if principal.Scope == "ADMIN" || principal.Scope == "admin" {
		return true
	}
	return false
}

func (g *PrincipalGuard) CanAccessAny(principal *TokenPrincipal, resourceOwnerIDs ...int64) bool {
	if principal == nil {
		return false
	}
	for _, id := range resourceOwnerIDs {
		if principal.UserID == id {
			return true
		}
	}
	if principal.Scope == "ADMIN" || principal.Scope == "admin" {
		return true
	}
	return false
}

// ============================================================
// Security Utils
// ============================================================

// SecurityUtils provides security utility functions.
type SecurityUtils struct{}

func NewSecurityUtils() *SecurityUtils {
	return &SecurityUtils{}
}

func (s *SecurityUtils) GenerateSecureToken(length int) (string, error) {
	if length <= 0 {
		length = 32
	}
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b), nil
}

func (s *SecurityUtils) GenerateAPIKey(prefix string) (string, error) {
	token, err := s.GenerateSecureToken(24)
	if err != nil {
		return "", err
	}
	return prefix + "_" + token, nil
}

func (s *SecurityUtils) ConstantTimeCompare(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	result := 0
	for i := 0; i < len(a); i++ {
		result |= int(a[i]) ^ int(b[i])
	}
	return result == 0
}

func (s *SecurityUtils) MaskEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return "****"
	}
	local := parts[0]
	if len(local) <= 2 {
		return "**@" + parts[1]
	}
	return local[:2] + strings.Repeat("*", len(local)-2) + "@" + parts[1]
}

func (s *SecurityUtils) MaskPhone(phone string) string {
	if len(phone) < 4 {
		return "****"
	}
	return strings.Repeat("*", len(phone)-4) + phone[len(phone)-4:]
}

// ============================================================
// Service Auth Properties
// ============================================================

// ServiceAuthProperties holds service-to-service authentication config.
type ServiceAuthProperties struct {
	Enabled         bool          `mapstructure:"enabled"`
	ServiceName     string        `mapstructure:"service-name"`
	SharedSecret    string        `mapstructure:"shared-secret"`
	TokenExpiry     time.Duration `mapstructure:"token-expiry"`
	AllowedServices []string      `mapstructure:"allowed-services"`
}

func NewServiceAuthProperties() *ServiceAuthProperties {
	return &ServiceAuthProperties{
		Enabled:       true,
		TokenExpiry:   1 * time.Hour,
		AllowedServices: []string{},
	}
}

// ============================================================
// Service Jwt Auth Filter
// ============================================================

// ServiceJwtAuthFilter validates service-to-service JWTs.
type ServiceJwtAuthFilter struct {
	validator *PlatformJwtValidator
}

func NewServiceJwtAuthFilter(validator *PlatformJwtValidator) *ServiceJwtAuthFilter {
	return &ServiceJwtAuthFilter{validator: validator}
}

func (f *ServiceJwtAuthFilter) Validate(tokenString string) (*TokenPrincipal, error) {
	return f.validator.ExtractPrincipal(tokenString)
}

// ============================================================
// Service Jwt Auth Token Provider
// ============================================================

// ServiceJwtAuthTokenProvider provides JWT tokens for service-to-service auth.
type ServiceJwtAuthTokenProvider struct {
	signingKeys *RsaSigningKeys
	issuer      string
	audience    string
	expiry      time.Duration
}

func NewServiceJwtAuthTokenProvider(signingKeys *RsaSigningKeys, issuer, audience string, expiry time.Duration) *ServiceJwtAuthTokenProvider {
	return &ServiceJwtAuthTokenProvider{
		signingKeys: signingKeys,
		issuer:      issuer,
		audience:    audience,
		expiry:      expiry,
	}
}

func (p *ServiceJwtAuthTokenProvider) GenerateToken(serviceName string, scopes []string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":   serviceName,
		"iss":   p.issuer,
		"aud":   p.audience,
		"iat":   now.Unix(),
		"exp":   now.Add(p.expiry).Unix(),
		"scope": strings.Join(scopes, " "),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(p.signingKeys.GetPrivateKey())
}

// ============================================================
// Platform Jwt Auth Filter (for HTTP middleware)
// ============================================================

// PlatformJwtAuthFilter validates JWTs from HTTP requests.
type PlatformJwtAuthFilter struct {
	validator  *PlatformJwtValidator
	headerName string
}

func NewPlatformJwtAuthFilter(validator *PlatformJwtValidator) *PlatformJwtAuthFilter {
	return &PlatformJwtAuthFilter{
		validator:  validator,
		headerName: "Authorization",
	}
}

func (f *PlatformJwtAuthFilter) ExtractToken(authHeader string) (string, error) {
	if authHeader == "" {
		return "", errors.New("missing authorization header")
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", errors.New("invalid authorization header format")
	}
	return strings.TrimSpace(parts[1]), nil
}

func (f *PlatformJwtAuthFilter) ValidateRequest(authHeader string) (*TokenPrincipal, error) {
	token, err := f.ExtractToken(authHeader)
	if err != nil {
		return nil, err
	}
	return f.validator.ExtractPrincipal(token)
}

// ============================================================
// Reactive Platform Jwt Auth Filter (for reactive streams)
// ============================================================

// ReactivePlatformJwtAuthFilter validates JWTs in reactive context.
type ReactivePlatformJwtAuthFilter struct {
	validator *PlatformJwtValidator
}

func NewReactivePlatformJwtAuthFilter(validator *PlatformJwtValidator) *ReactivePlatformJwtAuthFilter {
	return &ReactivePlatformJwtAuthFilter{validator: validator}
}

func (f *ReactivePlatformJwtAuthFilter) ValidateToken(tokenString string) (*TokenPrincipal, error) {
	return f.validator.ExtractPrincipal(tokenString)
}

// ============================================================
// Reactive Service Jwt Auth Filter
// ============================================================

// ReactiveServiceJwtAuthFilter validates service JWTs in reactive context.
type ReactiveServiceJwtAuthFilter struct {
	validator *PlatformJwtValidator
}

func NewReactiveServiceJwtAuthFilter(validator *PlatformJwtValidator) *ReactiveServiceJwtAuthFilter {
	return &ReactiveServiceJwtAuthFilter{validator: validator}
}

func (f *ReactiveServiceJwtAuthFilter) ValidateToken(tokenString string) (*TokenPrincipal, error) {
	return f.validator.ExtractPrincipal(tokenString)
}

// ============================================================
// Account Lookup Service
// ============================================================

// UserSummary represents a user summary for account lookup.
type UserSummary struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Active   bool   `json:"active"`
}

// AccountLookupService looks up user accounts.
type AccountLookupService interface {
	FindByID(ctx context.Context, id int64) (*UserSummary, error)
	FindByEmail(ctx context.Context, email string) (*UserSummary, error)
	FindByIDs(ctx context.Context, ids []int64) ([]*UserSummary, error)
}

// ============================================================
// Service Auth Auto Configuration
// ============================================================

// ServiceAuthAutoConfiguration auto-configures service authentication.
type ServiceAuthAutoConfiguration struct {
	props *ServiceAuthProperties
}

func NewServiceAuthAutoConfiguration(props *ServiceAuthProperties) *ServiceAuthAutoConfiguration {
	return &ServiceAuthAutoConfiguration{props: props}
}

func (c *ServiceAuthAutoConfiguration) GetTokenProvider() *ServiceJwtAuthTokenProvider {
	if !c.props.Enabled {
		return nil
	}
	return nil
}
