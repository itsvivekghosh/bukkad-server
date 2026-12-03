package bootstrap

import (
	"context"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/bhukkad/commerce/config"
	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/middleware"
	"github.com/bhukkad/commerce/pkg/logger"
)

type Server struct {
	app    *fiber.App
	config *config.Config
	log    *logger.Logger
	db     *database.Database
}

func NewServer(cfg *config.Config, log *logger.Logger, db *database.Database) *Server {
	app := fiber.New(fiber.Config{BodyLimit: cfg.Fiber.BodyLimit, ReadTimeout: cfg.Fiber.ReadTimeout, WriteTimeout: cfg.Fiber.WriteTimeout, IdleTimeout: cfg.Fiber.IdleTimeout, DisableStartupMessage: true})
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{AllowOrigins: "*", AllowMethods: "GET,POST,PUT,DELETE,OPTIONS", AllowHeaders: "Origin,Content-Type,Accept,Authorization,X-Request-ID,X-Trace-ID,X-Correlation-ID"}))
	app.Use(middleware.NewTraceMiddleware(log, cfg.App.Name).Handler())
	app.Use(middleware.NewRequestLoggingMiddleware(log).Handler())
	app.Use(middleware.NewResponseLoggingMiddleware(log).Handler())
	app.Use(middleware.NewRecoverMiddleware(log).Handler())
	app.Get("/health/live", func(c *fiber.Ctx) error { return c.SendString("OK") })
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		if err := db.HealthChecker.Readiness(c.Context()); err != nil { return c.Status(fiber.StatusServiceUnavailable).SendString("NOT READY") }; return c.SendString("OK") })

	return &Server{app: app, config: cfg, log: log, db: db}
}

func (s *Server) RegisterRoutes() {
	RegisterRoutes(s, s.log)
}

func (s *Server) Start() error {
	addr := s.config.Address()
	s.log.InfoContext(context.Background(), "server_starting", "address", addr, "environment", s.config.App.Environment)
	return s.app.Listen(addr)
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.log.InfoContext(ctx, "server_shutting_down")
	if err := s.app.ShutdownWithTimeout(10 * time.Second); err != nil {
		s.log.ErrorContext(ctx, "server_shutdown_error", "error", err)
	}
	s.db.Close()
	s.log.InfoContext(ctx, "server_shutdown_complete")
	return nil
}

func WaitForShutdownSignal() context.Context {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	go func() { <-ctx.Done(); stop() }()
	return ctx
}
