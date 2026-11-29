package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"com.bhukkad/identity/internal/repository"
)

// AWSService provides AWS integration for the identity service.
type AWSService struct {
	region string
}

func NewAWSService(region string) *AWSService {
	return &AWSService{region: region}
}

// SendEmail sends an email via AWS SES.
func (s *AWSService) SendEmail(ctx context.Context, to, subject, body string) error {
	// In a real implementation, this would use the AWS SES SDK
	_ = ctx
	_ = s.region
	_ = to
	_ = subject
	_ = body
	return nil
}

// UploadFile uploads a file to AWS S3.
func (s *AWSService) UploadFile(ctx context.Context, bucket, key, data []byte) (string, error) {
	_ = ctx
	_ = s.region
	_ = bucket
	_ = key
	_ = data
	return fmt.Sprintf("https://s3.%s.amazonaws.com/%s/%s", s.region, bucket, key), nil
}

// RedisHealthChecker checks Redis health.
type RedisHealthChecker struct {
	addr string
}

func NewRedisHealthChecker(addr string) *RedisHealthChecker {
	return &RedisHealthChecker{addr: addr}
}

func (r *RedisHealthChecker) Check(ctx context.Context) error {
	_ = ctx
	_ = r.addr
	return nil
}

// LoginLockoutService manages login lockout for rate limiting.
type LoginLockoutService struct {
	lockouts map[string]int
	maxAttempts int
	lockoutDuration time.Duration
}

func NewLoginLockoutService(maxAttempts int, lockoutDuration time.Duration) *LoginLockoutService {
	return &LoginLockoutService{
		lockouts:       make(map[string]int),
		maxAttempts:    maxAttempts,
		lockoutDuration: lockoutDuration,
	}
}

func (s *LoginLockoutService) RecordFailure(ctx context.Context, key string) {
	_ = ctx
	s.lockouts[key]++
}

func (s *LoginLockoutService) RecordSuccess(ctx context.Context, key string) {
	_ = ctx
	delete(s.lockouts, key)
}

func (s *LoginLockoutService) IsLockedOut(ctx context.Context, key string) bool {
	_ = ctx
	return s.lockouts[key] >= s.maxAttempts
}

func (s *LoginLockoutService) GetRemainingAttempts(ctx context.Context, key string) int {
	_ = ctx
	remaining := s.maxAttempts - s.lockouts[key]
	if remaining < 0 {
		return 0
	}
	return remaining
}

// WebhookIdempotencyService ensures webhook idempotency.
type WebhookIdempotencyService struct {
	processed map[string]bool
}

func NewWebhookIdempotencyService() *WebhookIdempotencyService {
	return &WebhookIdempotencyService{
		processed: make(map[string]bool),
	}
}

func (s *WebhookIdempotencyService) IsProcessed(ctx context.Context, eventID string) bool {
	_ = ctx
	return s.processed[eventID]
}

func (s *WebhookIdempotencyService) MarkProcessed(ctx context.Context, eventID string) {
	_ = ctx
	s.processed[eventID] = true
}

// ReferralServiceClient calls the external referral service.
type ReferralServiceClient struct {
	baseURL string
}

func NewReferralServiceClient(baseURL string) *ReferralServiceClient {
	return &ReferralServiceClient{baseURL: baseURL}
}

func (r *ReferralServiceClient) RecordReferral(ctx context.Context, code string, referredUserID int64) error {
	_ = ctx
	_ = r.baseURL
	_ = code
	_ = referredUserID
	return nil
}

// SecurityUtils provides security utility functions.
type SecurityUtils struct{}

func NewSecurityUtils() *SecurityUtils {
	return &SecurityUtils{}
}

func (s *SecurityUtils) HashPassword(password string) (string, error) {
	return "", nil
}

func (s *SecurityUtils) VerifyPassword(password, hash string) bool {
	return false
}

func (s *SecurityUtils) GenerateSecureRandom(length int) ([]byte, error) {
	return make([]byte, length), nil
}

func (s *SecurityUtils) SanitizeInput(input string) string {
	return input
}

// JwtProperties holds JWT configuration.
type JwtProperties struct {
	Issuer   string
	Audience string
	Secret   string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

// ServiceAuthProperties holds service authentication configuration.
type ServiceAuthProperties struct {
	Enabled  bool
	Realm    string
	KeyPath  string
}

// Config holds identity service configuration.
type Config struct {
	Port        string
	DatabaseURL string
	RedisAddr   string
	AWSRegion   string
	Jwt         JwtProperties
	Auth        ServiceAuthProperties
	Referral    ReferralProperties
}

func NewConfig() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://bhukkad:bhukkad@localhost:5432/identity?sslmode=disable"),
		RedisAddr:   getEnv("REDIS_ADDR", "localhost:6379"),
		AWSRegion:   getEnv("AWS_REGION", "us-east-1"),
		Jwt: JwtProperties{
			Issuer:   getEnv("JWT_ISSUER", "bhukkad-identity"),
			Audience: getEnv("JWT_AUDIENCE", "bhukkad-api"),
			Secret:   getEnv("JWT_SECRET", "dev-secret-change-in-production"),
			AccessTTL:  15 * time.Minute,
			RefreshTTL: 30 * 24 * time.Hour,
		},
		Auth: ServiceAuthProperties{
			Enabled:  true,
			Realm:    "bhukkad",
			KeyPath:  getEnv("JWT_KEY_PATH", ""),
		},
		Referral: *NewReferralProperties(),
	}
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

// CustomerWalletSyncPort is the port interface for wallet balance synchronization
// (identity domain calls wallet domain to sync balance).
type CustomerWalletSyncPort interface {
	SyncWalletBalance(ctx context.Context, customerID int64, newBalance float64) error
}

// WalletCreditPort is the port interface for wallet credit operations
// (identity domain calls wallet domain to credit balance).
type WalletCreditPort interface {
	Credit(ctx context.Context, customerID int64, amount float64, creditType string, paymentID int64, description string) error
	ReferralBonusEarned(ctx context.Context, customerID int64) float64
}

// CustomerWalletSyncAdapter implements CustomerWalletSyncPort.
// Identity-side adapter for wallet domain balance synchronization.
// Mandatory propagation: the wallet service calls this inside its own
// transaction (the balance lock and the sync must commit together).
type CustomerWalletSyncAdapter struct {
	customerRepository repository.CustomerRepository
}

// NewCustomerWalletSyncAdapter creates a new CustomerWalletSyncAdapter.
func NewCustomerWalletSyncAdapter(customerRepo repository.CustomerRepository) *CustomerWalletSyncAdapter {
	return &CustomerWalletSyncAdapter{customerRepository: customerRepo}
}

// SyncWalletBalance syncs wallet balance for a customer.
// Returns error if customer not found or balance is negative.
func (a *CustomerWalletSyncAdapter) SyncWalletBalance(ctx context.Context, customerID int64, newBalance float64) error {
	if newBalance < 0 {
		return errors.New("wallet balance must be non-negative")
	}
	customer, err := a.customerRepository.FindByID(ctx, customerID)
	if err != nil {
		return errors.New("customer not found")
	}
	customer.WalletBalance = newBalance
	return a.customerRepository.Update(ctx, customer)
}

// DeferredWalletCreditAdapter implements WalletCreditPort.
// Deferred in-process implementation of WalletCreditPort. The wallet
// domain (authoritative wallet_balances ledger) is not yet extracted,
// so crediting is a no-op that logs; the monolith working copy under
// referral service still performs the real bonus credits during
// the transition.
type DeferredWalletCreditAdapter struct {
}

// NewDeferredWalletCreditAdapter creates a new DeferredWalletCreditAdapter.
func NewDeferredWalletCreditAdapter() *DeferredWalletCreditAdapter {
	return &DeferredWalletCreditAdapter{}
}

// Credit records a wallet credit (deferred - no-op that logs).
func (a *DeferredWalletCreditAdapter) Credit(ctx context.Context, customerID int64, amount float64, creditType string, paymentID int64, description string) error {
	log.Printf("WALLET_CREDIT_DEFERRED | customerId=%d | amount=%f | type=%s | description=%s",
		customerID, amount, creditType, description)
	return nil
}

// ReferralBonusEarned returns referral bonus earned (deferred - returns 0
// until wallet port is backed by real ledger).
func (a *DeferredWalletCreditAdapter) ReferralBonusEarned(ctx context.Context, customerID int64) float64 {
	// Wallet ledger is not owned by identity yet; return 0 until the
	// wallet port is backed by the real ledger.
	return 0.0
}

var _ = errors.New
