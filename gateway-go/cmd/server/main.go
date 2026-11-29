package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/bhukkad/gateway-go/internal/cache"
	"github.com/bhukkad/gateway-go/internal/circuitbreaker"
	"github.com/bhukkad/gateway-go/internal/config"
	"github.com/bhukkad/gateway-go/internal/discovery"
	"github.com/bhukkad/gateway-go/internal/handler"
	"github.com/bhukkad/gateway-go/internal/middleware"
	"github.com/bhukkad/gateway-go/internal/proxy"
	"github.com/bhukkad/gateway-go/internal/ratelimit"
	"github.com/bhukkad/gateway-go/internal/retry"
	"github.com/bhukkad/gateway-go/internal/router"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/bhukkad/platform-go/v2/featureflag"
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

	// Initialize rate limiter
	rateLimiter := ratelimit.New(redisClient.GetUnderlyingClient(), ratelimit.Config{
		Enabled:           cfg.Gateway.RateLimit.Enabled,
		RequestsPerSecond: cfg.Gateway.RateLimit.RequestsPerSecond,
		Burst:             cfg.Gateway.RateLimit.Burst,
		Window:            cfg.Gateway.RateLimit.Window,
		KeyGenerator:      cfg.Gateway.RateLimit.KeyGenerator,
	})

	// Initialize circuit breaker manager
	cbManager := circuitbreaker.NewCircuitBreakerManager()

	// Initialize service discovery
	serviceDiscovery := discovery.New(discovery.Config{
		Enabled:         cfg.Gateway.ServiceDiscovery.Enabled,
		Registry:        cfg.Gateway.ServiceDiscovery.Registry,
		Addresses:       cfg.Gateway.ServiceDiscovery.Addresses,
		RefreshInterval: cfg.Gateway.ServiceDiscovery.RefreshInterval,
	})

	// Active upstream health probes (eject unhealthy nodes from rotation).
	var activeHealth *discovery.ActiveChecker
	if cfg.Gateway.Health.Enabled {
		activeHealth = discovery.NewActiveChecker(serviceDiscovery, discovery.ActiveCheckerConfig{
			Interval:           cfg.Gateway.Health.Interval,
			Path:               cfg.Gateway.Health.Path,
			Timeout:            cfg.Gateway.Health.Timeout,
			UnhealthyThreshold: cfg.Gateway.Health.UnhealthyThreshold,
			HealthyThreshold:   cfg.Gateway.Health.HealthyThreshold,
		})
		activeHealth.Start()
		defer activeHealth.Stop()
	}

	// Initialize reverse proxy
	reverseProxy := proxy.NewReverseProxy(proxy.Config{
		Timeouts: proxy.TimeoutConfig{
			RequestTimeout:      cfg.Gateway.Timeouts.RequestTimeout,
			IdleTimeout:         cfg.Gateway.Timeouts.IdleTimeout,
			DialTimeout:         cfg.Gateway.Timeouts.DialTimeout,
			TLSHandshakeTimeout: cfg.Gateway.Timeouts.TLSHandshakeTimeout,
		},
		ServiceDiscovery: serviceDiscovery,
		CircuitBreakerManager: cbManager,
		CircuitBreakerConfig: circuitbreaker.CircuitBreakerConfig{
			MaxRequests:      cfg.Gateway.CircuitBreaker.MaxRequests,
			Interval:         cfg.Gateway.CircuitBreaker.Interval,
			Timeout:          cfg.Gateway.CircuitBreaker.Timeout,
			FailureThreshold: cfg.Gateway.CircuitBreaker.FailureThreshold,
		},
		RateLimiter: rateLimiter,
		Retry: retry.Policy{
			Enabled:        cfg.Gateway.Retry.Enabled,
			MaxRetries:     cfg.Gateway.Retry.MaxRetries,
			InitialBackoff: cfg.Gateway.Retry.InitialBackoff,
			MaxBackoff:     cfg.Gateway.Retry.MaxBackoff,
			Multiplier:     cfg.Gateway.Retry.Multiplier,
		},
		GRPCEnabled: cfg.Gateway.GRPC.Enabled,
	})

	// Convert config routes to router routes
	routerRoutes := make([]router.RouteConfig, len(cfg.Gateway.Routes))
	for i, r := range cfg.Gateway.Routes {
		var rateLimit *router.RateLimitConfig
		if r.RateLimit != nil {
			rateLimit = &router.RateLimitConfig{
				Enabled:           r.RateLimit.Enabled,
				RequestsPerSecond: r.RateLimit.RequestsPerSecond,
				Burst:             r.RateLimit.Burst,
				Window:            r.RateLimit.Window,
				KeyGenerator:      r.RateLimit.KeyGenerator,
			}
		}

		var circuitBreaker *router.CircuitBreakerConfig
		if r.CircuitBreaker != nil {
			circuitBreaker = &router.CircuitBreakerConfig{
				Enabled:          r.CircuitBreaker.Enabled,
				MaxRequests:      r.CircuitBreaker.MaxRequests,
				Interval:         r.CircuitBreaker.Interval,
				Timeout:          r.CircuitBreaker.Timeout,
				FailureThreshold: r.CircuitBreaker.FailureThreshold,
			}
		}

		var transform *router.TransformConfig
		if r.Transform != nil {
			transform = &router.TransformConfig{
				RequestHeaders:  r.Transform.RequestHeaders,
				ResponseHeaders: r.Transform.ResponseHeaders,
				PathRewrite:     r.Transform.PathRewrite,
			}
		}

		var auth *router.AuthConfig
		if r.Auth != nil {
			auth = &router.AuthConfig{
				Required:   r.Auth.Required,
				Roles:      r.Auth.Roles,
				Scopes:     r.Auth.Scopes,
				AllowGuest: r.Auth.AllowGuest,
			}
		}

		routerRoutes[i] = router.RouteConfig{
			ID:            fmt.Sprintf("route-%d", i),
			Path:          r.Path,
			Service:       r.Service,
			Methods:       r.Methods,
			Timeout:       r.Timeout,
			Retries:       r.Retries,
			RateLimit:     rateLimit,
			CircuitBreaker: circuitBreaker,
			Transform:     transform,
			Auth:          auth,
		}
	}

	// Initialize router
	routeManager := router.NewRouteManager(routerRoutes)

	// Initialize auth service
	authConfig := auth.DefaultAuthConfig()
	authConfig.JWTSecret = "your-jwt-secret-change-in-production"
	underlyingRedisClient := redisClient.GetUnderlyingClient()
	authService := auth.NewAuthService(authConfig, &userStoreAdapter{}, &tokenStoreAdapter{}, underlyingRedisClient)

	// Initialize handlers
	gatewayHandler := handler.NewGatewayHandler(handler.GatewayHandlerConfig{
		ReverseProxy:     reverseProxy,
		RouteManager:     routeManager,
		RateLimiter:      rateLimiter,
		CircuitBreaker:   cbManager,
		ServiceDiscovery: serviceDiscovery,
		AuthService:      authService,
		Metrics:          metricsInstance,
		Tracer:           tracer,
		Logger:           logger.Logger(),
	})

	// Initialize Gin router
	gin.SetMode(cfg.Server.Mode)
	ginRouter := gin.New()
	ginRouter.Use(gin.Recovery())
	ginRouter.Use(tracer.GinMiddleware())
	ginRouter.Use(metricsInstance.GinMiddleware())

	// Security headers first so every response (including errors) carries them.
	ginRouter.Use(middleware.SecurityHeadersWithConfig(middleware.SecurityHeadersConfig{
		ContentTypeOptions:      cfg.Gateway.Security.ContentTypeOptions,
		FrameOptions:            cfg.Gateway.Security.FrameOptions,
		StrictTransportSecurity: cfg.Gateway.Security.StrictTransportSecurity,
		ContentSecurityPolicy:   cfg.Gateway.Security.ContentSecurityPolicy,
		ReferrerPolicy:          cfg.Gateway.Security.ReferrerPolicy,
		PermissionsPolicy:       cfg.Gateway.Security.PermissionsPolicy,
	}))

	ginRouter.Use(middleware.RequestID())

	// Body size limit rejects oversized uploads before proxying.
	ginRouter.Use(middleware.BodySizeLimit(cfg.Gateway.BodyLimits.MaxRequestBytes))

	// Access log with request_id, upstream, latency.
	ginRouter.Use(middleware.Logger(logger))

	// Response cache for idempotent public GETs.
	var cacheStore *cache.TTLCache
	if cfg.Gateway.Cache.Enabled {
		cacheStore = cache.New(cfg.Gateway.Cache.TTL, cfg.Gateway.Cache.MaxEntries)
		defer cacheStore.Close()
		ginRouter.Use(middleware.ResponseCache(cacheStore, middleware.CacheConfig{
			TTL:               cfg.Gateway.Cache.TTL,
			CacheablePrefixes: cfg.Gateway.Cache.CacheablePrefixes,
			MaxBodyBytes:      cfg.Gateway.Cache.MaxBodyBytes,
		}))
	}

	// API Versioning middleware
	if cfg.Gateway.APIVersioning.Enabled {
		ginRouter.Use(middleware.APIVersionMiddleware(middleware.APIVersionConfig{
			HeaderName:        cfg.Gateway.APIVersioning.HeaderName,
			QueryParam:        cfg.Gateway.APIVersioning.QueryParam,
			URLPrefix:         cfg.Gateway.APIVersioning.URLPrefix,
			DefaultVersion:    cfg.Gateway.APIVersioning.DefaultVersion,
			SupportedVersions: cfg.Gateway.APIVersioning.SupportedVersions,
		}))
	}

	// Kill Switch / Feature Flag middleware
	if cfg.Gateway.KillSwitch.Enabled {
		// Initialize feature flag store if needed
		var featureStore featureflag.FeatureFlagStore
		// Feature store would be initialized here with config
		ginRouter.Use(middleware.KillSwitchMiddleware(middleware.KillSwitchConfig{
			FeatureStore:   featureStore,
			KillSwitchFlag: cfg.Gateway.KillSwitch.KillSwitchFlag,
			FeatureFlags:   cfg.Gateway.KillSwitch.FeatureFlags,
			FailOpen:       cfg.Gateway.KillSwitch.FailOpen,
		}))
	}

	// Request Hedging middleware
	if cfg.Gateway.RequestHedging.Enabled {
		ginRouter.Use(middleware.HedgingMiddleware(middleware.HedgingConfig{
			MaxConcurrentRequests: cfg.Gateway.RequestHedging.MaxConcurrentRequests,
			HedgeDelay:            cfg.Gateway.RequestHedging.HedgeDelay,
			TotalTimeout:          cfg.Gateway.RequestHedging.TotalTimeout,
			HedgeHeader:           cfg.Gateway.RequestHedging.HedgeHeader,
			CancelOnFirstSuccess:  cfg.Gateway.RequestHedging.CancelOnFirstSuccess,
		}))
	}

	// SSE Consistent Hashing middleware
	if cfg.Gateway.SSEConsistentHash.Enabled {
		ginRouter.Use(middleware.SSEConsistentHashMiddleware(middleware.SSEConsistentHashConfig{
			HashHeader:   cfg.Gateway.SSEConsistentHash.HashHeader,
			FallbackToIP: cfg.Gateway.SSEConsistentHash.FallbackToIP,
			VirtualNodes: cfg.Gateway.SSEConsistentHash.VirtualNodes,
			Upstreams:    cfg.Gateway.SSEConsistentHash.Upstreams,
		}))
	}

	// Account Lockout middleware
	if cfg.Gateway.AccountLockout.Enabled {
		ginRouter.Use(middleware.AccountLockoutMiddleware(middleware.AccountLockoutConfig{
			RedisClient:    redisClient,
			AuthService:    authService,
			MaxAttempts:    cfg.Gateway.AccountLockout.MaxAttempts,
			LockoutDuration: cfg.Gateway.AccountLockout.LockoutDuration,
			AttemptWindow:  cfg.Gateway.AccountLockout.AttemptWindow,
			UserIDHeader:   cfg.Gateway.AccountLockout.UserIDHeader,
			IPHeader:       cfg.Gateway.AccountLockout.IPHeader,
			ProtectedPaths: cfg.Gateway.AccountLockout.ProtectedPaths,
		}))
	}

	// Request Validation middleware
	if cfg.Gateway.RequestValidation.Enabled {
		ginRouter.Use(middleware.RequestValidationMiddleware(middleware.ValidationConfig{
			MaxBodySize:          cfg.Gateway.RequestValidation.MaxBodySize,
			AllowedContentTypes:  cfg.Gateway.RequestValidation.AllowedContentTypes,
			RequiredHeaders:      cfg.Gateway.RequestValidation.RequiredHeaders,
			BlockedUserAgents:    cfg.Gateway.RequestValidation.BlockedUserAgents,
			AllowedMethods:       cfg.Gateway.RequestValidation.AllowedMethods,
			SkipPaths:            cfg.Gateway.RequestValidation.SkipPaths,
		}))
	}

	// Secure Cookie middleware
	if cfg.Gateway.SecureCookie.Enabled {
		ginRouter.Use(middleware.SecureCookieMiddleware(middleware.SecureCookieConfig{
			CookieName:            cfg.Gateway.SecureCookie.CookieName,
			Secure:                cfg.Gateway.SecureCookie.Secure,
			HttpOnly:              cfg.Gateway.SecureCookie.HttpOnly,
			SameSite:              cfg.Gateway.SecureCookie.SameSite,
			Domain:                cfg.Gateway.SecureCookie.Domain,
			Path:                  cfg.Gateway.SecureCookie.Path,
			MaxAge:                cfg.Gateway.SecureCookie.MaxAge,
			StripUpstreamCookies:  cfg.Gateway.SecureCookie.StripUpstreamCookies,
			ProxyCookieHeaders:    cfg.Gateway.SecureCookie.ProxyCookieHeaders,
		}))
	}

	// Authorization middleware (should be after auth)
	if cfg.Gateway.Authorization.Enabled {
		// Convert RBAC rules
		rbacRules := make([]middleware.RBACRule, len(cfg.Gateway.Authorization.RBACRules))
		for i, rule := range cfg.Gateway.Authorization.RBACRules {
			rbacRules[i] = middleware.RBACRule{
				Path:    rule.Path,
				Methods: rule.Methods,
				Roles:   rule.Roles,
				Scopes:  rule.Scopes,
				AllowAny: rule.AllowAny,
			}
		}
		ginRouter.Use(middleware.AuthorizationMiddleware(middleware.AuthorizationConfig{
			AuthService:          authService,
			ProtectedPaths:       cfg.Gateway.Authorization.ProtectedPaths,
			PublicPaths:          cfg.Gateway.Authorization.PublicPaths,
			RBACRules:            rbacRules,
			PassClaimsToUpstream: cfg.Gateway.Authorization.PassClaimsToUpstream,
			ClaimsHeaderPrefix:   cfg.Gateway.Authorization.ClaimsHeaderPrefix,
		}))
	}

	// Register routes
	gatewayHandler.RegisterRoutes(ginRouter)

	// Health check
	ginRouter.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":    "ok",
			"service":   "gateway",
			"timestamp": time.Now().UTC(),
		})
	})

	// Metrics endpoint
	ginRouter.GET("/metrics", gin.WrapH(metricsInstance.Handler()))

	// OpenAPI / Swagger UI
	doc := openapi.NewDocument(openapi.Info{Title: "API Gateway", Version: "1.0.0", Description: "Reverse proxy, routing, rate limiting, circuit breaking"})
	doc.Add("/health", "GET", "Health check", nil, nil)
	ginRouter.GET("/openapi.json", func(c *gin.Context) { c.JSON(200, doc) })
	ginRouter.GET("/docs", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(200, openapi.SwaggerHTML("API Gateway", "/openapi.json"))
	})

	// Everything else is proxied to the matched upstream route.
	ginRouter.NoRoute(gatewayHandler.ProxyHandler)

	// Read/write/idle timeouts wired from configuration.
	readTimeout := cfg.Server.ReadTimeout
	if readTimeout <= 0 {
		readTimeout = cfg.Gateway.Timeouts.RequestTimeout
	}
	writeTimeout := cfg.Server.WriteTimeout
	if writeTimeout <= 0 {
		writeTimeout = cfg.Gateway.Timeouts.WriteTimeout
	}
	idleTimeout := cfg.Server.IdleTimeout
	if idleTimeout <= 0 {
		idleTimeout = cfg.Gateway.Timeouts.IdleTimeout
	}

	srv := &http.Server{
		Addr:              ":" + strconv.Itoa(cfg.Server.Port),
		Handler:           ginRouter,
		ReadTimeout:       readTimeout,
		ReadHeaderTimeout: readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    1 << 20,
	}

	// Start server
	go func() {
		log.Info().Str("port", strconv.Itoa(cfg.Server.Port)).Msg("Starting HTTP server")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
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

	if err := srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Server forced to shutdown")
	}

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