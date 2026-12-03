package order

import (
	"github.com/bhukkad/commerce/internal/bootstrap"
	"github.com/bhukkad/commerce/internal/modules/order/controller"
	"github.com/bhukkad/commerce/internal/modules/order/repository"
	"github.com/bhukkad/commerce/internal/modules/order/service"
	"github.com/gofiber/fiber/v2"
)

// OrderModule represents the order module.
type OrderModule struct {
	OrderController *controller.OrderController
	CartController  *controller.CartController
	CouponController *controller.CouponController

	OrderService service.OrderService

	OrderRepository repository.OrderRepository
}

// NewOrderModule creates a new OrderModule with all dependencies.
func NewOrderModule(deps *bootstrap.Dependencies) *OrderModule {
	var orderRepo repository.OrderRepository
	if deps.GormClient != nil {
		orderRepo = repository.NewOrderGORMRepository(deps.GormClient)
	} else if deps.SQLClient != nil {
		orderRepo = repository.NewOrderJDBCRepository(deps.SQLClient)
	}

	orderSvc := service.NewOrderService(orderRepo, deps.Logger)

	return &OrderModule{
		OrderController:  controller.NewOrderController(orderSvc),
		CartController:   controller.NewCartController(orderSvc),
		CouponController: controller.NewCouponController(orderSvc),
		OrderService:     orderSvc,
		OrderRepository:  orderRepo,
	}
}

// RegisterRoutes registers the module routes.
func (m *OrderModule) RegisterRoutes(router fiber.Router) {
	m.OrderController.RegisterRoutes(router)
	m.CartController.RegisterRoutes(router)
	m.CouponController.RegisterRoutes(router)
}

// ModuleInterface defines the interface for module registration.
type ModuleInterface interface {
	RegisterRoutes(router fiber.Router)
}

// Ensure OrderModule implements ModuleInterface
var _ ModuleInterface = (*OrderModule)(nil)

// ModuleConfig holds module configuration.
type ModuleConfig struct {
	UseGORM bool
	UseJDBC bool
}

// DefaultModuleConfig returns default module configuration.
func DefaultModuleConfig() ModuleConfig {
	return ModuleConfig{
		UseGORM: true,
		UseJDBC: false,
	}
}

// InitializeModule initializes the order module with custom configuration.
func InitializeModule(deps *bootstrap.Dependencies, cfg ModuleConfig) *OrderModule {
	var orderRepo repository.OrderRepository

	if cfg.UseGORM && deps.GormClient != nil {
		orderRepo = repository.NewOrderGORMRepository(deps.GormClient)
	} else if cfg.UseJDBC && deps.SQLClient != nil {
		orderRepo = repository.NewOrderJDBCRepository(deps.SQLClient)
	} else if deps.GormClient != nil {
		orderRepo = repository.NewOrderGORMRepository(deps.GormClient)
	} else if deps.SQLClient != nil {
		orderRepo = repository.NewOrderJDBCRepository(deps.SQLClient)
	}

	orderSvc := service.NewOrderService(orderRepo, deps.Logger)

	return &OrderModule{
		OrderController:  controller.NewOrderController(orderSvc),
		CartController:   controller.NewCartController(orderSvc),
		CouponController: controller.NewCouponController(orderSvc),
		OrderService:     orderSvc,
		OrderRepository:  orderRepo,
	}
}