package user

import (
	"github.com/bhukkad/commerce/internal/bootstrap"
	"github.com/bhukkad/commerce/internal/modules/user/controller"
	"github.com/bhukkad/commerce/internal/modules/user/repository"
	"github.com/bhukkad/commerce/internal/modules/user/service"
	"github.com/gofiber/fiber/v2"
)

// UserModule represents the user module.
type UserModule struct {
	Controller *controller.UserController
	Service    service.UserService
	Repository repository.UserRepository
}

// NewUserModule creates a new UserModule with all dependencies.
func NewUserModule(deps *bootstrap.Dependencies) *UserModule {
	// Create repository (choose GORM or JDBC implementation)
	var repo repository.UserRepository
	if deps.GormClient != nil {
		repo = repository.NewUserGORMRepository(deps.GormClient)
	} else if deps.SQLClient != nil {
		repo = repository.NewUserJDBCRepository(deps.SQLClient)
	}

	// Create service
	svc := service.NewUserService(repo, deps.Logger)

	// Create controller
	ctrl := controller.NewUserController(svc)

	return &UserModule{
		Controller: ctrl,
		Service:    svc,
		Repository: repo,
	}
}

// RegisterRoutes registers the module routes.
func (m *UserModule) RegisterRoutes(router fiber.Router) {
	if m.Controller != nil {
		m.Controller.RegisterRoutes(router)
	}
}

// ModuleInterface defines the interface for module registration.
type ModuleInterface interface {
	RegisterRoutes(router fiber.Router)
}

// Ensure UserModule implements ModuleInterface
var _ ModuleInterface = (*UserModule)(nil)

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

// InitializeModule initializes the user module with custom configuration.
func InitializeModule(deps *bootstrap.Dependencies, cfg ModuleConfig) *UserModule {
	var repo repository.UserRepository

	if cfg.UseGORM && deps.GormClient != nil {
		repo = repository.NewUserGORMRepository(deps.GormClient)
	} else if cfg.UseJDBC && deps.SQLClient != nil {
		repo = repository.NewUserJDBCRepository(deps.SQLClient)
	} else if deps.GormClient != nil {
		repo = repository.NewUserGORMRepository(deps.GormClient)
	} else if deps.SQLClient != nil {
		repo = repository.NewUserJDBCRepository(deps.SQLClient)
	}

	svc := service.NewUserService(repo, deps.Logger)
	ctrl := controller.NewUserController(svc)

	return &UserModule{
		Controller: ctrl,
		Service:    svc,
		Repository: repo,
	}
}