package main

import (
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

	fmt.Println("DEBUG: connecting to database")
	db, err := database.New(database.DatabaseConfig{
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
	})
	if err != nil {
		fmt.Printf("DEBUG: db connect error: %v\n", err)
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	fmt.Println("DEBUG: running migrations")
	if err := database.Migrate(db, cfg.Database.MigrationPath); err != nil {
		fmt.Printf("DEBUG: migration error: %v\n", err)
		log.Fatal().Err(err).Msg("Failed to run migrations")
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
		log.Fatal().Err(err).Msg("Failed to initialize JWKS manager")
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

	fmt.Println("DEBUG: connecting to kafka")
	kafkaProducer, err := kafka.NewProducer(kafka.KafkaConfig{
		Brokers: cfg.Kafka.Brokers,
		Topic:   cfg.Kafka.Topic,
	})
	if err != nil {
		fmt.Printf("DEBUG: kafka connect error: %v\n", err)
		log.Fatal().Err(err).Msg("Failed to create Kafka producer")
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
