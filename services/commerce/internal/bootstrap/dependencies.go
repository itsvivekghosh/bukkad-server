package bootstrap

import (
	"context"
	"time"

	"github.com/bhukkad/commerce/config"
	"github.com/bhukkad/commerce/internal/infrastructure/database"
	user_entity "github.com/bhukkad/commerce/internal/modules/user/entity"
	order_entity "github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/logger"
	"gorm.io/gorm"
)

type Dependencies struct {
	Config    *config.Config
	Logger    *logger.Logger
	Database  *database.Database
	GormClient *database.GORMClient
	SQLClient *database.SQLClient
	Server    *Server
}

func Initialize(ctx context.Context) (*Dependencies, error) {
	cfg := &config.Config{
		App: config.AppConfig{
			Name:        "commerce-service",
			Environment: "development",
			Version:     "1.0.0",
		},
		Server: config.ServerConfig{
			Host:         "0.0.0.0",
			Port:         "8080",
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  120 * time.Second,
		},
		Database: config.DatabaseConfig{
			Host:            "localhost",
			Port:            5432,
			User:            "postgres",
			Password:        "postgres",
			Name:            "bhukkad",
			SSLMode:         "disable",
			MaxOpenConns:    25,
			MaxIdleConns:    5,
			ConnMaxLifetime: time.Hour,
			ConnMaxIdleTime: 30 * time.Minute,
		},
		Logging: config.LoggingConfig{
			Level:      "info",
			Format:     "json",
			Output:     "stdout",
			Service:    "commerce-service",
			Version:    "1.0.0",
			Environment: "development",
		},
		Fiber: config.FiberConfig{
			BodyLimit:      4 * 1024 * 1024,
			ReadTimeout:    30 * time.Second,
			WriteTimeout:   30 * time.Second,
			IdleTimeout:    120 * time.Second,
			RequestTimeout: 25 * time.Second,
		},
		Tracing: config.TracingConfig{
			Enabled:     true,
			ServiceName: "commerce-service",
			Exporter:    "stdout",
			Endpoint:    "localhost:4317",
			SampleRate:  1.0,
		},
		Metrics: config.MetricsConfig{
			Enabled: true,
			Path:    "/metrics",
			Port:    "9090",
		},
	}
	log := logger.New(logger.Config{Level: logger.Level(cfg.Logging.Level), Format: cfg.Logging.Format, Output: cfg.Logging.Output})
	log.InfoContext(ctx, "application_initializing", "service", cfg.App.Name, "environment", cfg.App.Environment, "version", cfg.App.Version)

	dbCfg := database.Config{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		Name:            cfg.Database.Name,
		SSLMode:         cfg.Database.SSLMode,
		MaxConns:        int32(cfg.Database.MaxOpenConns),
		MinConns:        int32(cfg.Database.MaxIdleConns),
		MaxConnLifetime: cfg.Database.ConnMaxLifetime,
		MaxConnIdleTime: cfg.Database.ConnMaxIdleTime,
	}

	db, err := database.NewDatabase(ctx, dbCfg)
	if err != nil {
		return nil, err
	}

	// Run GORM AutoMigrate to create all tables
	if err := runMigrations(db.GORM.DB()); err != nil {
		log.ErrorContext(ctx, "migration_failed", "error", err)
		return nil, err
	}
	log.InfoContext(ctx, "migrations_completed")

	server := NewServer(cfg, log, db)
	server.RegisterRoutes()
	return &Dependencies{
		Config:     cfg,
		Logger:     log,
		Database:   db,
		GormClient: db.GORM,
		SQLClient:  db.SQL,
		Server:     server,
	}, nil
}

func runMigrations(gormDB *gorm.DB) error {
	models := []interface{}{
		// User module entities
		&user_entity.User{},
		&user_entity.UserProfile{},
		&user_entity.UserAddress{},
		// Order module entities
		&order_entity.Order{},
		&order_entity.OrderItem{},
		&order_entity.Cart{},
		&order_entity.Coupon{},
		&order_entity.Subscription{},
		&order_entity.GroupOrder{},
		&order_entity.OrderInvoice{},
		&order_entity.RestaurantSettlement{},
		&order_entity.GiftCard{},
		&order_entity.OrderTimelineEvent{},
	}
	return gormDB.AutoMigrate(models...)
}

func (d *Dependencies) Close(ctx context.Context) error {
	if d.Server != nil {
		if err := d.Server.Shutdown(ctx); err != nil {
			d.Logger.ErrorContext(ctx, "dependencies_shutdown_error", "error", err)
		}
	}
	return nil
}
