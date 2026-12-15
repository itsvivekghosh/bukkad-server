package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: create-service <service-name>")
		os.Exit(1)
	}
	serviceName := os.Args[1]

	dirs := []string{
		"cmd/api",
		"internal/config",
		"internal/models",
		"internal/repos",
		"internal/services",
		"internal/controllers",
		"internal/controllers/middleware",
		"internal/dto/request",
		"internal/dto/response",
		"internal/events",
		"internal/di",
		"pkg",
	}

	basePath := filepath.Join("services", serviceName)
	for _, dir := range dirs {
		path := filepath.Join(basePath, dir)
		if err := os.MkdirAll(path, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating directory %s: %v\n", path, err)
			os.Exit(1)
		}
	}

	// Generate boilerplate files
	generateBoilerplate(basePath, serviceName)
	fmt.Printf("Service %s created successfully at %s\n", serviceName, basePath)
}

func generateBoilerplate(basePath, serviceName string) {
	files := map[string]string{
		filepath.Join(basePath, "go.mod"):                                         goModTemplate,
		filepath.Join(basePath, "cmd/api/main.go"):                                mainGoTemplate,
		filepath.Join(basePath, "internal/config/config.go"):                      configGoTemplate,
		filepath.Join(basePath, "internal/models/example.model.go"):               modelTemplate,
		filepath.Join(basePath, "internal/repos/example.repo.go"):                 repoTemplate,
		filepath.Join(basePath, "internal/services/example.service.go"):           serviceTemplate,
		filepath.Join(basePath, "internal/controllers/example.controller.go"):     controllerTemplate,
		filepath.Join(basePath, "internal/controllers/routes.go"):                 routesTemplate,
		filepath.Join(basePath, "internal/dto/request/create_example.request.go"): requestTemplate,
		filepath.Join(basePath, "internal/dto/response/example.response.go"):      responseTemplate,
		filepath.Join(basePath, "internal/events/events.go"):                      eventsTemplate,
		filepath.Join(basePath, "internal/di/container.go"):                       diContainerTemplate,
		filepath.Join(basePath, "internal/di/wire.go"):                            wireGoTemplate,
		filepath.Join(basePath, "Makefile"):                                       makefileTemplate,
		filepath.Join(basePath, "Dockerfile"):                                     dockerfileTemplate,
		filepath.Join(basePath, "docker-compose.yml"):                             dockerComposeTemplate,
		filepath.Join(basePath, "README.md"):                                      readmeTemplate,
	}

	for path, content := range files {
		tmpl, err := template.New("file").Parse(strings.ReplaceAll(content, "§BT§", "`"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing template for %s: %v\n", path, err)
			os.Exit(1)
		}
		var buf strings.Builder
		data := map[string]string{
			"ServiceName":      serviceName,
			"ServiceNameTitle": strings.Title(serviceName),
		}
		if err := tmpl.Execute(&buf, data); err != nil {
			fmt.Fprintf(os.Stderr, "Error executing template for %s: %v\n", path, err)
			os.Exit(1)
		}
		if err := os.WriteFile(path, []byte(buf.String()), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", path, err)
			os.Exit(1)
		}
	}
}

const goModTemplate = `module github.com/bhukkad/{{.ServiceName}}

go 1.21

require (
	github.com/gofiber/fiber/v2 v2.52.0
	github.com/jackc/pgx/v5 v5.5.0
	github.com/redis/go-redis/v9 v9.3.0
	github.com/google/uuid v1.5.0
	github.com/golang-jwt/jwt/v5 v5.2.0
	go.uber.org/zap v1.26.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/bytedance/sonic v1.9.1 // indirect
	github.com/cespare/xxhash/v2 v2.2.0 // indirect
	github.com/chenzhuoyu/base64x v0.0.0-20221006100803-4d2c7e1049d8 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	github.com/go-logr/logr v1.3.0 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/goccy/go-json v0.10.2 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgx/v5/pgxpool v5.5.0 // indirect
	github.com/klauspost/compress v1.15.9 // indirect
	github.com/klauspost/cpuid/v2 v2.2.4 // indirect
	github.com/modern-go/concurrent v0.0.0-20180304152058-7a2b5f7c6b4c // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/pierrec/lz4/v4 v4.1.15 // indirect
	github.com/twitchyliquid64/golang-asm v0.15.1 // indirect
	github.com/valyala/bytebufferpool v1.0.0 // indirect
	github.com/valyala/fasttemplate v1.2.1 // indirect
	github.com/valyala/gorpc v1.0.0 // indirect
	golang.org/x/arch v0.3.0 // indirect
	golang.org/x/crypto v0.14.0 // indirect
	golang.org/x/net v0.17.0 // indirect
	golang.org/x/sys v0.13.0 // indirect
	golang.org/x/text v0.13.0 // indirect
`

const mainGoTemplate = `package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/{{.ServiceName}}/internal/config"
	"github.com/{{.ServiceName}}/internal/controllers"
	"github.com/{{.ServiceName}}/internal/di"
	"github.com/{{.ServiceName}}/internal/repository"
	"github.com/{{.ServiceName}}/internal/service"
	"github.com/{{.ServiceName}}/platform/auth"
	"github.com/{{.ServiceName}}/platform/config"
	"github.com/{{.ServiceName}}/platform/observability"
	"github.com/{{.ServiceName}}/platform/outbox"
	"github.com/{{.ServiceName}}/platform/redis"
	"github.com/{{.ServiceName}}/platform/secrets"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"
)

func main() {
	ctx := context.Background()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// Database connection
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = config.GetDatabaseDSN(cfg.Database)
	}
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Create sql.DB wrapper for pgxpool (for outbox)
	sqlDB := stdlib.OpenDBFromPool(db)
	defer sqlDB.Close()

	// Initialize logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Redis connection
	redisClient, err := redis.NewClient(redis.DefaultConfig())
	if err != nil {
		slog.Error("failed to connect to Redis", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	// Initialize JWKS manager for JWT validation
	jwksURL := os.Getenv("JWKS_URL")
	if jwksURL == "" {
		jwksURL = "http://localhost:8080/.well-known/jwks.json"
	}
	issuer := os.Getenv("JWT_ISSUER")
	if issuer == "" {
		issuer = "bhukkad-auth"
	}
	audience := os.Getenv("JWT_AUDIENCE")
	if audience == "" {
		audience = "bhukkad-api"
	}
	if err := auth.InitJWKSManager(jwksURL, issuer, audience); err != nil {
		slog.Error("failed to initialize JWKS manager", "error", err)
		os.Exit(1)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	// ... other repos

	// Initialize services
	userService := service.NewUserService(userRepo)
	// ... other services

	// Initialize DI container
	container := di.NewContainer()
	container.Register("userService", func(ctx context.Context, c *di.Container) (interface{}, error) {
		return userService, nil
	})
	// ... register other services

	// Initialize handler
	handler := controllers.NewHandler(container)

	// Fiber app
	app := fiber.New(fiber.Config{
		Prefork:      false,
		BodyLimit:    4 * 1024 * 1024,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(cors.New())
	app.Use(limiter.New(limiter.Config{
		Max:        cfg.RateLimit.RequestsPerSecond,
		Expiration: cfg.RateLimit.Window,
	}))

	// Observability
	_, obsShutdown, err := observability.SetupObservability("{{.ServiceName}}-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		slog.Error("failed to setup observability", "error", err)
		os.Exit(1)
	}
	defer obsShutdown()

	// Register routes
	router := app.Group("/api/v1")
	controllers.RegisterRoutes(router, container)

	// Graceful shutdown
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)
	<-shutdown
	slog.Info("shutting down gracefully...")
	obsShutdown()
}
`

const configGoTemplate = `package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	Kafka    KafkaConfig
	RateLimit RateLimitConfig
}

type ServerConfig struct {
	Port         string        §BT§mapstructure:"port"§BT§
	ReadTimeout  time.Duration §BT§mapstructure:"read_timeout"§BT§
	WriteTimeout time.Duration §BT§mapstructure:"write_timeout"§BT§
}

type DatabaseConfig struct {
	Host            string        §BT§mapstructure:"host"§BT§
	Port            int           §BT§mapstructure:"port"§BT§
	User            string        §BT§mapstructure:"user"§BT§
	Password        string        §BT§mapstructure:"password"§BT§
	Name            string        §BT§mapstructure:"name"§BT§
	SSLMode         string        §BT§mapstructure:"sslmode"§BT§
	MaxConns        int32         §BT§mapstructure:"max_conns"§BT§
	MinConns        int32         §BT§mapstructure:"min_conns"§BT§
	MaxConnLifetime time.Duration §BT§mapstructure:"max_conn_lifetime"§BT§
	ReadReplicas    []ReplicaConfig §BT§mapstructure:"read_replicas"§BT§
}

type ReplicaConfig struct {
	DSN    string §BT§mapstructure:"dsn"§BT§
	Weight int    §BT§mapstructure:"weight"§BT§
}

type RedisConfig struct {
	Host     string §BT§mapstructure:"host"§BT§
	Port     int    §BT§mapstructure:"port"§BT§
	Password string §BT§mapstructure:"password"§BT§
	DB       int    §BT§mapstructure:"db"§BT§
}

type JWTConfig struct {
	Issuer   string §BT§mapstructure:"issuer"§BT§
	Audience string §BT§mapstructure:"audience"§BT§
}

type KafkaConfig struct {
	Brokers []string §BT§mapstructure:"brokers"§BT§
	Topic   string   §BT§mapstructure:"topic"§BT§
}

type RateLimitConfig struct {
	RequestsPerSecond int           §BT§mapstructure:"requests_per_second"§BT§
	Window            time.Duration §BT§mapstructure:"window"§BT§
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/etc/app/")
	viper.AutomaticEnv()

	// Defaults
	setDefaults()

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func setDefaults() {
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.read_timeout", "30s")
	viper.SetDefault("server.write_timeout", "30s")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "bhukkad")
	viper.SetDefault("database.password", "bhukkad")
	viper.SetDefault("database.name", "bhukkad")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("database.max_conns", 500)
	viper.SetDefault("database.min_conns", 100)
	viper.SetDefault("database.max_conn_lifetime", "30m")
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("jwt.issuer", "bhukkad-auth")
	viper.SetDefault("jwt.audience", "bhukkad-api")
	viper.SetDefault("rate_limit.requests_per_second", 1000)
	viper.SetDefault("rate_limit.window", "1m")
}

func GetDatabaseDSN(cfg DatabaseConfig) string {
	return "postgres://" + cfg.User + ":" + cfg.Password + "@" + cfg.Host + ":" + string(rune(cfg.Port)) + "/" + cfg.Name + "?sslmode=" + cfg.SSLMode
}
`

const modelTemplate = `package models

import (
	"time"
	"github.com/google/uuid"
)

// {{.ServiceNameTitle}} represents <description>.
type {{.ServiceNameTitle}} struct {
	ID        uuid.UUID  §BT§json:"id" db:"id"§BT§
	CreatedAt time.Time  §BT§json:"created_at" db:"created_at"§BT§
	UpdatedAt time.Time  §BT§json:"updated_at" db:"updated_at"§BT§
	// Domain fields...
}

// TableName returns the database table name.
func ({{.ServiceNameTitle}}) TableName() string {
	return "{{.ServiceName}}"
}
`

const repoTemplate = `package repos

import (
	"context"
	"github.com/{{.ServiceName}}/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ExampleRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*models.Example, error)
	GetByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*models.Example, error)
	Create(ctx context.Context, entity *models.Example) error
	Update(ctx context.Context, entity *models.Example) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, offset, limit int) ([]*models.Example, int, error)
}

type exampleRepository struct {
	db *pgxpool.Pool
}

func NewExampleRepository(db *pgxpool.Pool) ExampleRepository {
	return &exampleRepository{db: db}
}

func (r *exampleRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Example, error) {
	var e models.Example
	err := r.db.QueryRow(ctx, "SELECT id, name, created_at, updated_at FROM examples WHERE id = $1", id).Scan(&e.ID, &e.Name, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *exampleRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*models.Example, error) {
	if len(ids) == 0 {
		return map[uuid.UUID]*models.Example{}, nil
	}
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "$" + string(rune('1'+i))
		args[i] = id
	}
	query := "SELECT id, name, created_at, updated_at FROM examples WHERE id IN (" + strings.Join(placeholders, ",") + ")"
	rows, err := r.db.Query(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[uuid.UUID]*models.Example)
	for rows.Next() {
		var e models.Example
		rows.Scan(&e.ID, &e.Name, &e.CreatedAt, &e.UpdatedAt)
		result[e.ID] = &e
	}
	return result, rows.Err()
}

func (r *exampleRepository) Create(ctx context.Context, entity *models.Example) error {
	_, err := r.db.Exec(ctx, "INSERT INTO examples (id, name, created_at, updated_at) VALUES ($1, $2, NOW(), NOW())", entity.ID, entity.Name)
	return err
}

func (r *exampleRepository) Update(ctx context.Context, entity *models.Example) error {
	_, err := r.db.Exec(ctx, "UPDATE examples SET name = $2, updated_at = NOW() WHERE id = $1", entity.ID, entity.Name)
	return err
}

func (r *exampleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, "DELETE FROM examples WHERE id = $1", id)
	return err
}

func (r *exampleRepository) List(ctx context.Context, offset, limit int) ([]*models.Example, int, error) {
	rows, err := r.db.Query(ctx, "SELECT id, name, created_at, updated_at FROM examples ORDER BY created_at DESC LIMIT $1 OFFSET $2", limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var entities []*models.Example
	for rows.Next() {
		var e models.Example
		if err := rows.Scan(&e.ID, &e.Name, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, 0, err
		}
		entities = append(entities, &e)
	}

	var total int
	err = r.db.QueryRow(ctx, "SELECT COUNT(*) FROM examples").Scan(&total)
	return entities, total, err
}
`

const serviceTemplate = `package services

import (
	"context"
	"fmt"

	"github.com/{{.ServiceName}}/internal/models"
	"github.com/{{.ServiceName}}/internal/repos"
	"github.com/{{.ServiceName}}/platform/service"
)

type ExampleService struct {
	*service.BaseService
	repo ExampleRepository
}

func NewExampleService(repo ExampleRepository, base *service.BaseService) *ExampleService {
	return &ExampleService{
		BaseService: base,
		repo:        repo,
	}
}

type CreateExampleRequest struct {
	Name string
}

type ExampleResponse struct {
	ID        string §BT§json:"id"§BT§
	Name      string §BT§json:"name"§BT§
	CreatedAt string §BT§json:"created_at"§BT§
}

func (s *ExampleService) Create(ctx context.Context, req *CreateExampleRequest) (*models.Example, error) {
	entity := &models.Example{
		Name: req.Name,
	}
	if err := s.repo.Create(ctx, entity); err != nil {
		return nil, service.ServiceError("CREATE_FAILED", "failed to create entity", err)
	}
	return entity, nil
}

func (s *ExampleService) GetByID(ctx context.Context, id string) (*models.Example, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, service.ServiceError("INVALID_ID", "invalid UUID format", err)
	}
	return s.repo.GetByID(ctx, uid)
}
`

const controllerTemplate = `package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/{{.ServiceName}}/internal/services"
	"github.com/{{.ServiceName}}/internal/dto/request"
	"github.com/{{.ServiceName}}/internal/dto/response"
)

type ExampleController struct {
	service *services.ExampleService
}

func NewExampleController(svc *services.ExampleService) *ExampleController {
	return &ExampleController{service: svc}
}

func (h *ExampleController) RegisterRoutes(router fiber.Router) {
	examples := router.Group("/examples")
	examples.Post("/", h.Create)
	examples.Get("/:id", h.GetByID)
}

func (h *ExampleController) Create(c *fiber.Ctx) error {
	var req request.CreateExampleRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	resp, err := h.service.Create(c.UserContext(), &request.CreateExampleRequest{Name: req.Name})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(response.ExampleResponse{
		ID:        resp.ID.String(),
		Name:      resp.Name,
		CreatedAt: resp.CreatedAt.Format(time.RFC3339),
	})
}

func (h *ExampleController) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	resp, err := h.service.GetByID(c.UserContext(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "NOT_FOUND"})
	}
	return c.JSON(response.ExampleResponse{
		ID:        resp.ID.String(),
		Name:      resp.Name,
		CreatedAt: resp.CreatedAt.Format(time.RFC3339),
	})
}
`

const routesTemplate = `package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/{{.ServiceName}}/internal/controllers"
	"github.com/{{.ServiceName}}/internal/di"
)

func RegisterRoutes(router fiber.Router, container *di.Container) {
	// Example: userCtrl := di.GetUserController(container)
	// userCtrl.RegisterRoutes(router.Group("/users"))
	
	// Health check
	router.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "{{.ServiceName}}"})
	})
}
`

const requestTemplate = `package request

type CreateExampleRequest struct {
	Name string §BT§json:"name" validate:"required,min=1,max=100"§BT§
}
`

const responseTemplate = `package response

import "time"

type ExampleResponse struct {
	ID        string    §BT§json:"id"§BT§
	Name      string    §BT§json:"name"§BT§
	CreatedAt time.Time §BT§json:"created_at"§BT§
}
`

const eventsTemplate = `package events

type ExampleCreatedEvent struct {
	ID        string    §BT§json:"id"§BT§
	Name      string    §BT§json:"name"§BT§
	CreatedAt time.Time §BT§json:"created_at"§BT§
}
`

const diContainerTemplate = `package di

import (
	"context"
	"sync"
)

type Container struct {
	mu        sync.RWMutex
	services  map[string]interface{}
	factories map[string]FactoryFunc
	init      map[string]bool
}

type FactoryFunc func(ctx context.Context, c *Container) (interface{}, error)

func NewContainer() *Container {
	return &Container{
		services:  make(map[string]interface{}),
		factories: make(map[string]FactoryFunc),
		init:      make(map[string]bool),
	}
}

func (c *Container) Register(name string, factory FactoryFunc) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.factories[name] = factory
}

func (c *Container) Get(ctx context.Context, name string) (interface{}, error) {
	c.mu.RLock()
	initialized := c.init[name]
	service := c.services[name]
	factory := c.factories[name]
	c.mu.RUnlock()

	if initialized {
		return service, nil
	}

	if factory == nil {
		return nil, ErrNotRegistered
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.init[name] {
		return c.services[name], nil
	}

	svc, err := factory(ctx, c)
	if err != nil {
		return nil, err
	}

	c.services[name] = svc
	c.init[name] = true
	return svc, nil
}

func (c *Container) MustGet(ctx context.Context, name string) interface{} {
	svc, err := c.Get(ctx, name)
	if err != nil {
		panic(err)
	}
	return svc
}

var ErrNotRegistered = errors.New("service not registered")
`

const wireGoTemplate = `//go:build wireinject
// +build wireinject

package di

import (
	"github.com/google/wire"
	"github.com/{{.ServiceName}}/internal/config"
	"github.com/{{.ServiceName}}/internal/repository"
	"github.com/{{.ServiceName}}/internal/services"
	"github.com/{{.ServiceName}}/internal/controllers"
	"github.com/{{.ServiceName}}/platform/database"
	"github.com/{{.ServiceName}}/platform/redis"
)

var ServiceSet = wire.NewSet(
	repository.NewUserRepository,
	services.NewUserService,
	controllers.NewUserController,
	// Add other providers...
)

func InitializeContainer(cfg *config.Config) (*Container, error) {
	wire.Build(
		ServiceSet,
		database.NewPool,
		redis.NewClient,
		NewContainer,
	)
	return nil, nil
}
`

const makefileTemplate = `.PHONY: build test lint run docker-build docker-run

build:
	go build -o bin/{{.ServiceName}} ./cmd/api

test:
	go test ./... -v -race

lint:
	golangci-lint run --timeout=5m ./...

run:
	go run ./cmd/api

docker-build:
	docker build -t {{.ServiceName}}:latest .

docker-run:
	docker-compose up -d

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

generate:
	go generate ./...

tidy:
	go mod tidy

check-file-size:
	@find . -name "*.go" -not -path "./vendor/*" -not -path "*/.git/*" | xargs wc -l | awk '$1 > 400 {print "FILE TOO LONG:", $2, "(" $1 " lines)"}'

check-docs:
	go run ./tools/check-docs/main.go ./...

check-naming:
	go run ./tools/enforce-naming/main.go

.PHONY: build test lint run docker-build docker-run migrate-up migrate-down generate tidy check-file-size check-docs check-naming
`

const dockerfileTemplate = `FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /{{.ServiceName}} ./cmd/api

FROM alpine:3.18

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /{{.ServiceName}} .

ENV PORT=8080

EXPOSE 8080

CMD ["./{{.ServiceName}}"]
`

const dockerComposeTemplate = `version: '3.8'

services:
  {{.ServiceName}}:
    build:
      context: .
      dockerfile: Dockerfile
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgres://bhukkad:bhukkad@postgres:5432/bhukkad?sslmode=disable
      - REDIS_URL=redis://redis:6379
      - JWT_ISSUER=bhukkad-auth
      - JWT_AUDIENCE=bhukkad-api
      - JWKS_URL=http://identity-service:8080/.well-known/jwks.json
    depends_on:
      - postgres
      - redis

  postgres:
    image: postgres:15-alpine
    environment:
      - POSTGRES_USER=bhukkad
      - POSTGRES_PASSWORD=bhukkad
      - POSTGRES_DB=bhukkad
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

volumes:
  postgres_data:
`

const readmeTemplate = `# {{.ServiceNameTitle}} Service

## Overview
This service handles <brief description of service responsibility>.

## Architecture
- **Framework**: Go 1.21 + Fiber v2
- **Database**: PostgreSQL 15 with pgx/v5
- **Cache**: Redis 7
- **Message Queue**: Kafka
- **Observability**: OpenTelemetry + Jaeger + Prometheus

## Directory Structure
§BT§§BT§§BT§
{{.ServiceName}}/
├── cmd/api/main.go          # Entry point
├── internal/
│   ├── config/              # Configuration
│   ├── models/              # Domain models (*.model.go)
│   ├── repos/               # Repositories (*.repo.go)
│   ├── services/            # Business logic (*.service.go)
│   ├── controllers/         # HTTP handlers (*.controller.go)
│   ├── dto/                 # DTOs (request/response)
│   ├── events/              # Event definitions
│   └── di/                  # Dependency injection
├── pkg/                     # Public packages
├── go.mod
├── Makefile
├── Dockerfile
├── docker-compose.yml
└── README.md
§BT§§BT§§BT§

## Quick Start

### Prerequisites
- Go 1.21+
- PostgreSQL 15+
- Redis 7+
- Docker & Docker Compose

### Running Locally
§BT§§BT§§BT§bash
# Start dependencies
docker-compose up -d postgres redis

# Run migrations
make migrate-up

# Run service
make run
§BT§§BT§§BT§

## Testing
§BT§§BT§§BT§bash
make test
§BT§§BT§§BT§

## Linting
§BT§§BT§§BT§bash
make lint
§BT§§BT§§BT§

## Building
§BT§§BT§§BT§bash
make build
§BT§§BT§§BT§

## Docker
§BT§§BT§§BT§bash
make docker-build
make docker-run
§BT§§BT§§BT§

## Configuration
Environment variables (see §BT§.env.example§BT§):
- §BT§DATABASE_URL§BT§ - PostgreSQL connection string
- §BT§REDIS_URL§BT§ - Redis connection string
- §BT§JWT_ISSUER§BT§ - JWT issuer
- §BT§JWT_AUDIENCE§BT§ - JWT audience
- §BT§JWKS_URL§BT§ - JWKS endpoint URL

## API Endpoints
- §BT§GET /health§BT§ - Health check
- §BT§GET /api/v1/health/live§BT§ - Liveness probe
- §BT§GET /api/v1/health/ready§BT§ - Readiness probe

## Contributing
1. Run §BT§make lint§BT§ before committing
2. Run §BT§make test§BT§ before pushing
3. Keep files under 400 lines
4. Document all exported functions
5. Follow naming conventions (see §BT§tools/enforce-naming§BT§)
`
