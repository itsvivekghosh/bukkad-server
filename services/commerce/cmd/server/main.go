package main

import (
	platformRuntime "github.com/bhukkad/platform/runtime"
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bhukkad/commerce/internal/config"
	"github.com/bhukkad/commerce/internal/server"
	"github.com/bhukkad/commerce/pkg/database"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
	"github.com/bhukkad/commerce/pkg/secrets"
	"github.com/bhukkad/platform/auth"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)
func main() {
	// Initialize GC tuning for 100K TPS
	platformRuntime.InitGC()

	fmt.Println("DEBUG: main starting")
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	fmt.Println("DEBUG: loading config")
	cfg, err := config.LoadPlatformConfig()
	if err != nil {
		fmt.Printf("DEBUG: config load error: %v\n", err)
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	fmt.Printf("DEBUG: config loaded, db host=%s, port=%d\n", cfg.Database.Host, cfg.Database.Port)

	level, err := zerolog.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	log.Info().Msg("Starting Bhukkad Commerce Go Service")
	dbCfg := database.DatabaseConfig{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		Name:            cfg.Database.Name,
		SSLMode:         cfg.Database.SSLMode,
		MaxConns:        cfg.Database.MaxConns,
		MinConns:        cfg.Database.MinConns,
		MaxConnLifetime: cfg.Database.MaxConnLifetime,
		MigrationPath:   cfg.Database.MigrationPath,
		// Read replica support for scaling read traffic
		ReadReplicaDSNs:   cfg.Database.ReadReplicaDSNs,
		ReadReplicaWeight: cfg.Database.ReadReplicaWeight,
		ReadMaxConns:      cfg.Database.ReadMaxConns,
		ReadMinConns:      cfg.Database.ReadMinConns,
	}
	db, err := database.New(dbCfg)
	if err != nil {
		fmt.Printf("DEBUG: db connect error: %v\n", err)
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	// Boot-time auto-migration is a dev convenience only; at scale,
	// migrations must run as a dedicated job (concurrent replicas racing
	// DDL on boot is unsafe). Set SKIP_AUTO_MIGRATE=true in production.
	if os.Getenv("SKIP_AUTO_MIGRATE") == "true" {
		log.Info().Msg("skipping auto-migrate (SKIP_AUTO_MIGRATE=true)")
	} else if err := database.Migrate(db, cfg.Database.MigrationPath); err != nil {
		log.Error().Err(err).Msg("migration failed (set SKIP_AUTO_MIGRATE=true if schema is managed externally)")
	}

	fmt.Println("DEBUG: connecting to redis")
	redisClient, err := redis.New(redis.RedisConfig{
		Host:     cfg.Redis.Host,
		Port:     cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	if err != nil {
		fmt.Printf("DEBUG: redis connect error: %v\n", err)
		log.Fatal().Err(err).Msg("Failed to connect to Redis")
	}
	defer redisClient.Close()

	// Initialize JWKS manager for JWT validation
	jwksURL := cfg.JWT.JWKSURL
	if jwksURL == "" {
		jwksURL = "http://localhost:8080/.well-known/jwks.json"
	}
	issuer := cfg.JWT.Issuer
	if issuer == "" {
		issuer = "bhukkad-auth"
	}
	audience := cfg.JWT.Audience
	if audience == "" {
		audience = "bhukkad-api"
	}
	if err := auth.InitJWKSManager(jwksURL, issuer, audience); err != nil {
		// Non-fatal: the auth middleware lazily retries JWKS initialization
		// on first authenticated request (identity may still be booting).
		log.Warn().Err(err).Msg("JWKS manager init failed at startup; will retry lazily")
	}

	// Secrets management: HashiCorp Vault with environment-variable fallback.
	secretsClient := secrets.New(secrets.Config{
		Address: os.Getenv("VAULT_ADDR"),
		Token:   os.Getenv("VAULT_TOKEN"),
		Mount:   os.Getenv("VAULT_MOUNT"),
	})
	_, err = secretsClient.GetSecretString(context.Background(), "commerce/jwt-secret", "secret")
	if err != nil {
		log.Warn().Err(err).Msg("jwt secret not available from vault")
	} else {
		log.Info().Msg("jwt secret loaded from vault")
	}
	log.Info().Bool("vault_available", secretsClient.IsVaultAvailable()).Msg("secrets client initialized")

		var kafkaProducer *kafka.Producer
	if len(cfg.Kafka.Brokers) > 0 {
		fmt.Println("DEBUG: connecting to kafka")
		kafkaProducer, err = kafka.NewProducer(kafka.KafkaConfig{
			Brokers: cfg.Kafka.Brokers,
			Topic:   cfg.Kafka.Topic,
		})
		if err != nil {
			fmt.Printf("DEBUG: kafka connect error: %v\n", err)
			log.Warn().Err(err).Msg("Failed to create Kafka producer, continuing without Kafka")
		} else {
			defer kafkaProducer.Close()
		}
	} else {
		log.Info().Msg("Kafka brokers not configured, skipping Kafka connection")
	}
	defer kafkaProducer.Close()

	fmt.Println("DEBUG: creating server")
	srv := server.New(cfg, db, redisClient, kafkaProducer)

	fmt.Println("DEBUG: setting up shutdown")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Info().Msg("Shutdown signal received")
		cancel()
	}()

	fmt.Println("DEBUG: starting server")
	if err := srv.Start(ctx); err != nil {
		fmt.Printf("DEBUG: server error: %v\n", err)
		log.Fatal().Err(err).Msg("Server failed")
	}

	log.Info().Msg("Service stopped gracefully")
}
