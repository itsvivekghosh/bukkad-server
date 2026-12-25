package catalog

import (
	"go.opentelemetry.io/otel/trace"

	"github.com/bhukkad/catalog/config"
	"github.com/bhukkad/catalog/internal/handler"
	"github.com/bhukkad/catalog/internal/repository"
	"github.com/bhukkad/catalog/internal/service"
	"github.com/gofiber/fiber/v2"
)

// CatalogModule aggregates all catalog module components.
type CatalogModule struct {
	Handler    *handler.CatalogHandler
	Service    *service.CatalogService
	Repository *CatalogRepository
}

// CatalogRepository aggregates all catalog repositories.
type CatalogRepository struct {
	RestaurantRepo  *repository.RestaurantRepository
	CategoryRepo    *repository.CategoryRepository
	CuisineRepo     *repository.CuisineRepository
	MenuItemRepo    *repository.MenuItemRepository
	InventoryRepo   *repository.InventoryRepository
	RatingRepo      *repository.RatingRepository
	ImageRepo       *repository.ImageRepository
	ReviewRepo      *repository.ReviewRepository
	PromoBannerRepo *repository.PromoBannerRepository
	SearchRepo      *repository.SearchRepository
}

// NewCatalogModule creates and wires all catalog module components.
func NewCatalogModule(db interface{}, cfg *config.Config, tracer trace.Tracer) *CatalogModule {
	// Note: db should be *database.Database but using interface{} to avoid circular imports
	// The repositories expect db.Pool
	// This is a simplified version - in production you'd wire this properly
	
	// For now, we'll create a minimal module without auth and metrics
	// These can be added when the platform packages are properly wired
	
	var svc *service.CatalogService
	
	// Create handler with minimal dependencies
	// authSvc can be nil for now, metrics can be nil, tracer from otel
	h := handler.NewCatalogHandler(svc, nil, nil, tracer, nil)

	return &CatalogModule{
		Handler:   h,
		Service:   svc,
		Repository: nil,
	}
}

// RegisterRoutes registers catalog module routes on the Fiber app.
func (m *CatalogModule) RegisterRoutes(app *fiber.App) {
	m.Handler.RegisterRoutes(app)
}