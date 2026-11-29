package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"
	"github.com/gofiber/fiber/v2"
	go_redis "github.com/redis/go-redis/v9"

	"com.bhukkad/identity/internal/aws"
	"com.bhukkad/identity/internal/config"
	"com.bhukkad/identity/internal/handler"
	"com.bhukkad/identity/internal/middleware"
	"com.bhukkad/identity/internal/ratelimit"
	"com.bhukkad/identity/internal/repository"
	"com.bhukkad/identity/internal/service"
	"com.bhukkad/identity/internal/util"
	"com.bhukkad/identity/internal/observability"
	"com.bhukkad/platform-lib/migrate"
	"com.bhukkad/platform-lib/outbox"
)

// redisHealthAdapter adapts *go_redis.Client to RedisConnectionFactory interface.
type redisHealthAdapter struct {
	client *go_redis.Client
}

func (a *redisHealthAdapter) Ping(ctx context.Context) error {
	return a.client.Ping(ctx).Err()
}

func main() {
	cfg, err := config.Load(os.Getenv("IDENTITY_CONFIG_FILE"))
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DATABASE_URL)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.PingContext(context.Background()); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	// Auto-migrate: ensure required tables exist
	_ = migrate.Run(context.Background(), db, `
		CREATE TABLE IF NOT EXISTS outbox_events (
			id bigserial PRIMARY KEY,
			aggregate_id bigint NOT NULL,
			aggregate_type character varying(50) NOT NULL,
			event_type character varying(80) NOT NULL,
			payload text NOT NULL,
			status character varying(20) NOT NULL DEFAULT 'pending',
			created_at timestamp(6) without time zone NOT NULL DEFAULT NOW(),
			processed_at timestamp(6) without time zone
		);
		CREATE INDEX IF NOT EXISTS idx_outbox_status_created ON outbox_events (status, created_at);
	`)

	// Initialize Redis client
	redisClient := go_redis.NewClient(&go_redis.Options{
		Addr:     cfg.REDIS_URL,
		Password: "", // no password by default
		DB:       0,
	})
	defer redisClient.Close()

	// Test Redis connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Printf("warning: failed to connect to Redis: %v", err)
	} else {
		log.Println("Redis connection established")
	}

	// Initialize repositories (SQL-backed for core auth, stubs for others)
	customerRepo := repository.NewSQLCustomerRepository(db)
	userRepo := repository.NewSQLUserRepository(db)
	addressRepo := repository.NewSQLAddressRepository(db)
	adminRepo := repository.NewSQLAdminRepository(db)
	refreshTokenRepo := repository.NewSQLRefreshTokenRepository(db)
	passwordResetRepo := repository.NewSQLPasswordResetTokenRepository(db)
	deviceTokenRepo := repository.NewSQLDeviceTokenRepository(db)
	tenantRepo := repository.NewSQLTenantRepository(db)
	membershipPlanRepo := repository.NewSQLMembershipPlanRepository(db)
	customerMembershipRepo := repository.NewSQLCustomerMembershipRepository(db)
	affiliateCodeRepo := repository.NewSQLAffiliateCodeRepository(db)
	affiliateReferralRepo := repository.NewSQLAffiliateReferralRepository(db)
	apiKeyRepo := repository.NewSQLApiKeyRepository(db)
	ownerRepo := repository.NewSQLRestaurantOwnerRepository(db)
	favoriteRepo := repository.NewSQLFavoriteRestaurantRepository(db)
	consentRecordRepo := repository.NewSQLConsentRecordRepository(db)
	auditRepo := repository.NewSQLAuditEventRepository(db)
	fraudRepo := repository.NewSQLFraudEventRepository(db)

	// Initialize services
	passwordService := service.NewPasswordService()

	jwtConfig := service.JwtConfig{
		HMACSecret:   cfg.JWT_SECRET,
		Issuer:       cfg.JWT_ISSUER,
		Audience:     cfg.JWT_AUDIENCE,
		AccessTTL:    time.Duration(cfg.AccessTTLMinutes) * time.Minute,
		RefreshTTL:   time.Duration(cfg.RefreshTTLDays) * 24 * time.Hour,
	}
	jwtService, err := service.NewJwtService(jwtConfig)
	if err != nil {
		log.Fatalf("failed to create JWT service: %v", err)
	}

	totpService := service.NewTotpService(
		"Bhukkad",
		userRepo,
		customerRepo,
		adminRepo,
	)

	refreshTokenService := service.NewRefreshTokenService(
		refreshTokenRepo,
		passwordResetRepo,
		30*24*time.Hour,
	)

	identityService := service.NewIdentityService(
		customerRepo,
		userRepo,
		adminRepo,
		refreshTokenRepo,
		passwordResetRepo,
		passwordService,
		jwtService,
		totpService,
		refreshTokenService,
	)

	// Referral service
	referralService := service.NewReferralService(
		customerRepo,
		affiliateCodeRepo,
		affiliateReferralRepo,
	)

	// Device token service
	deviceTokenService := service.NewDeviceTokenService(deviceTokenRepo)
	deviceTokenService.SetPushSender(service.NewHTTPPushSender(os.Getenv("PUSH_FCM_ENDPOINT"), os.Getenv("PUSH_API_KEY")))
	// APNs push sender for iOS
	deviceTokenService.SetAPNsPushSender(service.NewAPNsPushSender(
		os.Getenv("PUSH_APNS_ENDPOINT"),
		os.Getenv("PUSH_APNS_AUTH_KEY"),
		os.Getenv("PUSH_APNS_TOPIC"),
	))

	// API key service
	apiKeyService := service.NewApiKeyService(apiKeyRepo)

	// Event publisher
	eventPublisher := service.NewIdentityEventPublisher()
	idOutbox := outbox.NewClient(outbox.NewSQLRepository(db))
	eventPublisher.SetOutbox(idOutbox)
	go outbox.NewRelay(idOutbox, outbox.PublisherFunc(func(ctx context.Context, e *outbox.Event) error {
		log.Printf("identity outbox publish: type=%s aggregate=%s", e.EventType, e.AggregateID)
		return nil
	}), 5*time.Second, 100, 5).Run(context.Background())

	// RevokeAccessEpoch service (Redis-backed token invalidation)

	// Account profile service
	accountProfileService := service.NewAccountProfileService(
		userRepo,
		ownerRepo,
		deviceTokenRepo,
		favoriteRepo,
		customerRepo,
		eventPublisher,
	)

	// Address service
	addressService := service.NewAddressService(
		customerRepo,
		addressRepo,
		eventPublisher,
	)

	// Consent service
	consentService := service.NewConsentService(consentRecordRepo)

	// Tenant service
	tenantService := service.NewTenantService(tenantRepo)

	// Membership plan service
	membershipPlanService := service.NewMembershipPlanService(membershipPlanRepo)

	// Customer membership service
	customerMembershipService := service.NewCustomerMembershipService(
		customerMembershipRepo,
		membershipPlanRepo,
		customerRepo,
	)

	// Membership service
	_ = service.NewMembershipService(
		membershipPlanRepo,
		customerMembershipRepo,
		customerRepo,
	)

	// Fraud service
	fraudService := service.NewFraudService(fraudRepo, customerRepo)

	// Config from loader (JWT_SECRET already in cfg)
	_ = config.JwtProperties{
		Secret:           cfg.JWT_SECRET,
		TtlMinutes:       int64(cfg.AccessTTLMinutes),
		AccessTtlMinutes: int64(cfg.AccessTTLMinutes),
		RefreshTtlDays:   int64(cfg.RefreshTTLDays),
		Audience:         cfg.JWT_AUDIENCE,
	}
	_ = config.NewPlatformConfig()
	securityConfig := config.LoadSecurityConfig()
	_ = securityConfig

	// AWS service
	_ = aws.NewIdentityAwsService(
		nil, // S3 client - would be initialized with AWS SDK in production
		nil, // Secrets Manager client
		nil, // KMS client
		os.Getenv("AWS_REGION"),
	)

	// Rate limiting services
	lockoutProps := ratelimit.NewLoginLockoutProperties()
	loginLockoutService := ratelimit.NewLoginLockoutService(lockoutProps)

	// Security utils
	securityUtils := util.NewSecurityUtils(customerRepo)

	// User tier resolver
	_ = ratelimit.NewUserTierResolver(securityUtils, nil)

// Redis health checker

	// Initialize handlers
	authHandler := handler.NewAuthHandler(identityService)
	customerHandler := handler.NewCustomerHandler(identityService)
	customerHandler.SetProfileService(accountProfileService)
	referralHandler := handler.NewReferralHandler(referralService)
	deviceTokenHandler := handler.NewDeviceTokenHandler(deviceTokenService)
	apiKeyHandler := handler.NewApiKeyHandler(apiKeyService)
	fraudAuditHandler := handler.NewFraudAuditHandler(auditRepo, fraudRepo, fraudService)
	tenantMembershipHandler := handler.NewTenantMembershipHandler(
		tenantService,
		membershipPlanService,
		customerMembershipService,
	)
	healthHandler := handler.NewHealthHandler()

	// New handlers
	adminUserHandler := handler.NewAdminUserHandler(accountProfileService)
	affiliateHandler := handler.NewAffiliateHandler(
		affiliateCodeRepo,
		affiliateReferralRepo,
		customerRepo,
	)
	complianceHandler := handler.NewComplianceHandler(auditRepo)
	complianceHandler.SetConsentService(consentService)
	complianceHandler.SetCascadeRepos(deviceTokenRepo, addressRepo, favoriteRepo)
	customerAccountHandler := handler.NewCustomerAccountHandler(
		customerRepo,
		addressRepo,
		addressService,
	)
	customerSelfHandler := handler.NewCustomerSelfHandler(
		accountProfileService,
		deviceTokenRepo,
		addressService,
		referralService,
	)
	// JWKS handler
	jwksHandler := handler.NewJwksHandler(jwtService)
	keyRotationHandler := handler.NewKeyRotationHandler(jwtService)
	platformHandler := handler.NewPlatformHandler()
	tenantHandler := handler.NewTenantHandler(tenantService)

	// Login lockout middleware applied to auth routes.
	loginLockoutMiddleware := middleware.NewLoginLockoutMiddleware(loginLockoutService)

	// JWT authorization middleware for protected groups (disabled when no key configured).
	authzValidator, authzEnabled := middleware.NewJWTValidatorFromEnv()
	authzFilter := middleware.NewAuthorizationFilter(authzValidator, authzEnabled, "identity-default", "http")
	authzMiddleware := func() []fiber.Handler { return []fiber.Handler{authzFilter.Middleware()} }

	router := handler.NewRouter(
		authHandler,
		customerHandler,
		referralHandler,
		deviceTokenHandler,
		apiKeyHandler,
		fraudAuditHandler,
		tenantMembershipHandler,
		healthHandler,
		adminUserHandler,
		affiliateHandler,
		complianceHandler,
		customerAccountHandler,
		customerSelfHandler,
		jwksHandler,
		keyRotationHandler,
		platformHandler,
		tenantHandler,
		loginLockoutMiddleware.Middleware(),
		authzMiddleware()...,
	)
	app := router.App()

	// Prometheus metrics endpoint
	app.Get("/metrics", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		return c.SendString(observability.Metrics())
	})

	go func() {
		port := cfg.Port
		log.Printf("Identity service starting on port %s", port)
		if err := app.Listen(":" + port); err != nil {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down identity...")
	if err := app.Shutdown(); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("Identity exited")
}
