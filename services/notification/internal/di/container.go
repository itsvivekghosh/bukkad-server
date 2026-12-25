package di

import (
	"github.com/bhukkad/notification/internal/config"
	"github.com/bhukkad/notification/internal/consumer"
	"github.com/bhukkad/notification/internal/delivery"
	drepo "github.com/bhukkad/notification/internal/domain/repository"
	"github.com/bhukkad/notification/internal/events"
	"github.com/bhukkad/notification/internal/handler/http"
	"github.com/bhukkad/notification/internal/preference"
	"github.com/bhukkad/notification/internal/repository"
	"github.com/bhukkad/notification/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Container struct {
	Config             *config.Config
	DB                 *pgxpool.Pool
	NotificationRepo   drepo.NotificationRepository
	TemplateRepo       drepo.TemplateRepository
	PreferenceRepo     *preference.PreferenceRepository
	NotificationService *service.NotificationService
	PreferenceService  *preference.PreferenceService
	DeliveryTracker    *delivery.DeliveryTracker
	EventPublisher     *events.EventPublisher
	NotificationHandler *http.NotificationHandler
	NotificationConsumer *consumer.NotificationConsumer
}

func NewContainer(cfg *config.Config, db *pgxpool.Pool) *Container {
	notificationRepo := repository.NewNotificationRepository(db)
	templateRepo := repository.NewTemplateRepository(db)
	preferenceRepo := preference.NewPreferenceRepository(db)

	notificationService := service.NewNotificationService(notificationRepo, templateRepo, db)
	preferenceService := preference.NewPreferenceService(preferenceRepo)
	deliveryTracker := delivery.NewDeliveryTracker(db, notificationRepo)

	eventPublisher := events.NewEventPublisher(cfg.Kafka.Brokers, cfg.Kafka.Topic)
	notificationHandler := http.NewNotificationHandler(notificationService)
	notificationConsumer := consumer.NewNotificationConsumer(cfg.Kafka.Brokers, cfg.Kafka.Topic, cfg.Kafka.GroupID, notificationService, 12)

	return &Container{
		Config:              cfg,
		DB:                  db,
		NotificationRepo:    notificationRepo,
		TemplateRepo:        templateRepo,
		PreferenceRepo:      preferenceRepo,
		NotificationService: notificationService,
		PreferenceService:   preferenceService,
		DeliveryTracker:     deliveryTracker,
		EventPublisher:      eventPublisher,
		NotificationHandler: notificationHandler,
		NotificationConsumer: notificationConsumer,
	}
}

func (c *Container) Close() error {
	if c.EventPublisher != nil {
		c.EventPublisher.Close()
	}
	if c.NotificationConsumer != nil {
		c.NotificationConsumer.Close()
	}
	if c.DB != nil {
		c.DB.Close()
	}
	return nil
}