package main

import (
	"context"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/bhukkad/identity-go/internal/config"
	"github.com/bhukkad/identity-go/internal/handler"
	"github.com/bhukkad/identity-go/internal/repository"
	"github.com/bhukkad/identity-go/internal/service"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/bhukkad/platform-go/v2/kafka"
	"github.com/bhukkad/platform-go/v2/observability/logging"
	"github.com/bhukkad/platform-go/v2/observability/metrics"
	"github.com/bhukkad/platform-go/v2/openapi"
	"github.com/bhukkad/platform-go/v2/observability/tracing"
	"github.com/bhukkad/platform-go/v2/redis"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

func main() {
	// Load configuration
	cfg, err := config.Load("")
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Initialize logging
	logger := logging.New(logging.Config{
		Level:      cfg.Log.Level,
		Format:     cfg.Log.Format,
		Output:     cfg.Log.Output,
		FilePath:   cfg.Log.FilePath,
		MaxSize:    cfg.Log.MaxSize,
		MaxBackups: cfg.Log.MaxBackups,
		MaxAge:     cfg.Log.MaxAge,
		Compress:   cfg.Log.Compress,
	})
	log.Logger = *logger.Logger()

	// Initialize database
	db, err := database.New(context.Background(), database.DatabaseConfig{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		Name:            cfg.Database.Name,
		SSLMode:         cfg.Database.SSLMode,
		MaxConns:        cfg.Database.MaxConns,
		MinConns:        cfg.Database.MinConns,
		MaxConnLifetime: cfg.Database.MaxConnLifetime,
		MaxConnIdleTime: cfg.Database.MaxConnIdleTime,
		MigrationPath:   cfg.Database.MigrationPath,
		MigrateOnStart:  cfg.Database.MigrateOnStart,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	// Initialize Redis
	redisClient, err := redis.New(context.Background(), redis.RedisConfig{
		Host:         cfg.Redis.Host,
		Port:         cfg.Redis.Port,
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		PoolSize:     cfg.Redis.PoolSize,
		MinIdleConns: cfg.Redis.MinIdleConns,
		DialTimeout:  cfg.Redis.DialTimeout,
		ReadTimeout:  cfg.Redis.ReadTimeout,
		WriteTimeout: cfg.Redis.WriteTimeout,
		MaxRetries:   cfg.Redis.MaxRetries,
		EnableCluster: cfg.Redis.EnableCluster,
		ClusterNodes: cfg.Redis.ClusterNodes,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to Redis")
	}
	defer redisClient.Close()

	// Initialize Kafka producer
	kafkaProducer, err := kafka.NewProducer(kafka.ProducerConfig{
		Brokers:         cfg.Kafka.Brokers,
		Topic:           cfg.Kafka.Topic,
		Acks:            cfg.Kafka.Producer.Acks,
		Retries:         cfg.Kafka.Producer.Retries,
		BatchSize:       cfg.Kafka.Producer.BatchSize,
		BatchTimeout:    cfg.Kafka.Producer.BatchTimeout,
		Compression:     cfg.Kafka.Producer.Compression,
		MaxMessageBytes: cfg.Kafka.Producer.MaxMessageBytes,
		Idempotent:      cfg.Kafka.Producer.Idempotent,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create Kafka producer")
	}
	defer kafkaProducer.Close()

	// Initialize metrics
	metricsInstance := metrics.New(metrics.Config{
		Enabled:   cfg.Metrics.Enabled,
		Path:      cfg.Metrics.Path,
		Port:      cfg.Metrics.Port,
		Namespace: cfg.Metrics.Namespace,
		Subsystem: cfg.Metrics.Subsystem,
	})

	// Initialize tracer
	tracer, err := tracing.New(tracing.Config{
		Enabled:            cfg.Tracing.Enabled,
		ServiceName:        cfg.Tracing.ServiceName,
		Environment:        cfg.Tracing.Environment,
		ExporterType:       cfg.Tracing.ExporterType,
		Endpoint:           cfg.Tracing.Endpoint,
		Insecure:           cfg.Tracing.Insecure,
		SampleRate:         cfg.Tracing.SampleRate,
		BatchTimeout:       cfg.Tracing.BatchTimeout,
		MaxExportBatchSize: cfg.Tracing.MaxExportBatchSize,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize tracer")
	}
	defer tracer.Shutdown(context.Background())

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	clientRepo := repository.NewOAuth2ClientRepository(db)
	authCodeRepo := repository.NewOAuth2AuthorizationCodeRepository(db)
	accessTokenRepo := repository.NewOAuth2AccessTokenRepository(db)
	refreshTokenRepo := repository.NewOAuth2RefreshTokenRepository(db)
	emailVerRepo := repository.NewEmailVerificationRepository(db)
	phoneVerRepo := repository.NewPhoneVerificationRepository(db)
	passwordResRepo := repository.NewPasswordResetRepository(db)
	deviceRepo := repository.NewDeviceRepository(db)
	consentRepo := repository.NewConsentRepository(db)

	// Extended repositories
	extendedRepo := repository.NewExtendedRepository(db)

	// Initialize services
	identityService := service.NewIdentityService(
		userRepo,
		sessionRepo,
		clientRepo,
		authCodeRepo,
		accessTokenRepo,
		refreshTokenRepo,
		emailVerRepo,
		phoneVerRepo,
		passwordResRepo,
		deviceRepo,
		consentRepo,
		extendedRepo, // ConsentRecordRepositoryInterface
		extendedRepo, // MFABackupCodeRepositoryInterface
		extendedRepo, // AccountLockoutRepositoryInterface
		extendedRepo, // LoginAuditRepositoryInterface
		extendedRepo, // ApiKeyRepositoryInterface
		extendedRepo, // TenantRepositoryInterface
		extendedRepo, // AddressRepositoryInterface
		extendedRepo, // MembershipPlanRepositoryInterface
		extendedRepo, // CustomerMembershipRepositoryInterface
		extendedRepo, // FavoriteRepositoryInterface
		extendedRepo, // AffiliateCodeRepositoryInterface
		extendedRepo, // AffiliateReferralRepositoryInterface
		extendedRepo, // NotificationPreferenceRepositoryInterface
		extendedRepo, // WalletCreditRepositoryInterface
		kafkaProducer,
		redisClient,
		logger,
	)

	// Initialize handlers
	identityHandler := handler.NewIdentityHandler(identityService, identityService.GetAuthService(), metricsInstance, tracer)

	// Initialize Gin router
	gin.SetMode(cfg.Server.Mode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(tracer.GinMiddleware())
	router.Use(metricsInstance.GinMiddleware())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "ok",
			"service":   "identity",
			"timestamp": time.Now().UTC(),
		})
	})

	// Metrics endpoint
	router.GET("/metrics", gin.WrapH(metricsInstance.Handler()))

	// OpenAPI / Swagger UI
	doc := openapi.NewDocument(openapi.Info{Title: "Identity Service API", Version: "1.0.0", Description: "Authentication, OAuth2, MFA, users, tenants"})
	doc.Add("/health", "GET", "Health check", nil, nil)
	doc.Add("/api/v1/auth/register", "POST", "Register a user", []string{"auth"}, nil)
	doc.Add("/api/v1/auth/login", "POST", "Login", []string{"auth"}, nil)
	doc.Add("/api/v1/oauth2/token", "POST", "OAuth2 token", []string{"oauth2"}, nil)
	router.GET("/openapi.json", func(c *gin.Context) { c.JSON(200, doc) })
	router.GET("/docs", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(200, openapi.SwaggerHTML("Identity Service API", "/openapi.json"))
	})

	// API routes
	api := router.Group("/api/v1")
	identityHandler.RegisterRoutes(api)

	// Start server
	go func() {
		log.Info().Str("port", strconv.Itoa(cfg.Server.Port)).Msg("Starting HTTP server")
		if err := router.Run(":" + strconv.Itoa(cfg.Server.Port)); err != nil {
			log.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Shutdown tracer
	tracer.Shutdown(ctx)

	log.Info().Msg("Server exited")
}