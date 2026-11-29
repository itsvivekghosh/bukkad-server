package main

import (
	"strconv"
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bhukkad/admin-go/internal/config"
	"github.com/bhukkad/admin-go/internal/handler"
	"github.com/bhukkad/admin-go/internal/repository"
	"github.com/bhukkad/admin-go/internal/service"
	"github.com/bhukkad/platform-go/v2/auth"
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
	adminRepo := repository.NewAdminRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	configRepo := repository.NewConfigRepository(db)
	featureFlagRepo := repository.NewFeatureFlagRepository(db)
	moderationRepo := repository.NewModerationRepository(db)
	analyticsRepo := repository.NewAnalyticsRepository(db)
	dlqRepo := repository.NewDLQRepository(db)
	gdprRepo := repository.NewGDPRRepository(db)
	experimentRepo := repository.NewExperimentRepository(db)
	tenantMeteringRepo := repository.NewTenantMeteringRepository(db)
	migrationCallbackRepo := repository.NewMigrationCallbackRepository(db)
	disputeRepo := repository.NewDisputeRepository(db)
	supportTicketRepo := repository.NewSupportTicketRepository(db)

	// Initialize services
	adminService := service.NewAdminService(
		adminRepo,
		auditRepo,
		configRepo,
		featureFlagRepo,
		moderationRepo,
		analyticsRepo,
		dlqRepo,
		gdprRepo,
		experimentRepo,
		tenantMeteringRepo,
		migrationCallbackRepo,
		kafkaProducer,
		logger,
	)

	// Initialize support service with external order/wallet clients.
	orderLookup := service.NewHTTPOrderLookup(getenvDefault("ORDER_SERVICE_URL", "http://order-service:8080"))
	walletCreditor := service.NewHTTPWalletCreditor(getenvDefault("WALLET_SERVICE_URL", "http://wallet-service:8080"))
	supportService := service.NewSupportService(disputeRepo, supportTicketRepo, auditRepo, orderLookup, walletCreditor, logger)

	// Initialize auth service
	authConfig := auth.DefaultAuthConfig()
	authConfig.JWTSecret = "your-jwt-secret-change-in-production"
	underlyingRedisClient := redisClient.GetUnderlyingClient()
	authService := auth.NewAuthService(authConfig, &userStoreAdapter{}, &tokenStoreAdapter{}, underlyingRedisClient)

	// Initialize handlers
	adminHandler := handler.NewAdminHandler(adminService, authService, metricsInstance, tracer)
	supportHandler := handler.NewSupportHandler(supportService, authService, metricsInstance, tracer)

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
			"service":   "admin",
			"timestamp": time.Now().UTC(),
		})
	})

	// Metrics endpoint
	router.GET("/metrics", gin.WrapH(metricsInstance.Handler()))

	// OpenAPI / Swagger UI
	doc := openapi.NewDocument(openapi.Info{Title: "Admin Service API", Version: "1.0.0", Description: "Admin users, RBAC, moderation, analytics, DLQ, GDPR, experiments"})
	doc.Add("/health", "GET", "Health check", nil, nil)
	doc.Add("/api/v1/admin/users", "GET", "List admin users", []string{"admin"}, nil)
	doc.Add("/api/v1/experiments", "POST", "Create experiment", []string{"experiments"}, nil)
	router.GET("/openapi.json", func(c *gin.Context) { c.JSON(200, doc) })
	router.GET("/docs", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(200, openapi.SwaggerHTML("Admin Service API", "/openapi.json"))
	})

	// API routes
	api := router.Group("/api/v1")
	adminHandler.RegisterRoutes(api)
	supportHandler.RegisterRoutes(api)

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

// Simple adapters for auth service
type userStoreAdapter struct{}

func (a *userStoreAdapter) CreateUser(ctx context.Context, user *auth.User) error { return nil }
func (a *userStoreAdapter) GetUserByID(ctx context.Context, id string) (*auth.User, error) { return nil, nil }
func (a *userStoreAdapter) GetUserByEmail(ctx context.Context, email string) (*auth.User, error) { return nil, nil }
func (a *userStoreAdapter) GetUserByPhone(ctx context.Context, phone string) (*auth.User, error) { return nil, nil }
func (a *userStoreAdapter) UpdateUser(ctx context.Context, user *auth.User) error { return nil }
func (a *userStoreAdapter) DeleteUser(ctx context.Context, id string) error { return nil }
func (a *userStoreAdapter) ListUsers(ctx context.Context, filter auth.UserFilter) ([]*auth.User, int64, error) { return nil, 0, nil }

type tokenStoreAdapter struct{}

func (a *tokenStoreAdapter) StoreRefreshToken(ctx context.Context, userID, token, sessionID string, expiry time.Duration) error { return nil }
func (a *tokenStoreAdapter) GetRefreshToken(ctx context.Context, token string) (*auth.RefreshToken, error) { return nil, nil }
func (a *tokenStoreAdapter) RevokeRefreshToken(ctx context.Context, token string) error { return nil }
func (a *tokenStoreAdapter) RevokeUserTokens(ctx context.Context, userID string) error { return nil }
func (a *tokenStoreAdapter) StoreAccessToken(ctx context.Context, token string, claims *auth.Claims, expiry time.Duration) error { return nil }
func (a *tokenStoreAdapter) GetAccessToken(ctx context.Context, token string) (*auth.Claims, error) { return nil, nil }
func (a *tokenStoreAdapter) IsTokenRevoked(ctx context.Context, token string) (bool, error) { return true, nil }

func getenvDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}