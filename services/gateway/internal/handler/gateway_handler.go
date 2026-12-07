package gateway

import (
	"github.com/bhukkad/gateway/internal/models"
	"github.com/bhukkad/gateway/internal/service"
	"github.com/gofiber/fiber/v2"
)

type GatewayHandler struct {
	service *service.GatewayService
}

func NewGatewayHandler(svc *service.GatewayService) *GatewayHandler {
	return &GatewayHandler{service: svc}
}

func (h *GatewayHandler) RegisterRoutes(app *fiber.App) {
	api := app.Group("/api/v1/gateway")

	// Service registry
	api.Post("/services", h.RegisterService)
	api.Get("/services", h.ListServices)
	api.Get("/services/:name", h.GetService)
	api.Delete("/services/:name", h.DeregisterService)

	// Route management
	routes := api.Group("/routes")
	routes.Post("/", h.CreateRoute)
	routes.Get("/", h.ListRoutes)
	routes.Get("/:id", h.GetRoute)
	routes.Put("/:id", h.UpdateRoute)
	routes.Delete("/:id", h.DeleteRoute)

	// Health check for services
	api.Get("/health/:service", h.ServiceHealth)

	// Proxy endpoint - forwards requests to registered services
	app.All("/proxy/:service/*", h.ProxyRequest)

	// Health check
	app.Get("/health", h.HealthCheck)
}

func (h *GatewayHandler) RegisterService(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(503).JSON(fiber.Map{"error": "service unavailable"})
	}
	
	var req struct {
		Name        string            `json:"name" validate:"required"`
		URL         string            `json:"url" validate:"required,url"`
		HealthPath  string            `json:"health_path"`
		Metadata    map[string]string `json:"metadata"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	serviceInfo, err := h.service.RegisterService(c.Context(), req.Name, req.URL, req.HealthPath, req.Metadata)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(serviceInfo)
}

func (h *GatewayHandler) ListServices(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(503).JSON(fiber.Map{"error": "service unavailable"})
	}
	services, err := h.service.ListServices(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(services)
}

func (h *GatewayHandler) GetService(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(503).JSON(fiber.Map{"error": "service unavailable"})
	}
	name := c.Params("name")
	service, err := h.service.GetService(c.Context(), name)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "service not found"})
	}
	return c.JSON(service)
}

func (h *GatewayHandler) DeregisterService(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(503).JSON(fiber.Map{"error": "service unavailable"})
	}
	name := c.Params("name")
	if err := h.service.DeregisterService(c.Context(), name); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(204)
}

func (h *GatewayHandler) CreateRoute(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(503).JSON(fiber.Map{"error": "service unavailable"})
	}
	var req models.RouteRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	route, err := h.service.CreateRoute(c.Context(), &req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(route)
}

func (h *GatewayHandler) ListRoutes(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(503).JSON(fiber.Map{"error": "service unavailable"})
	}
	routes, err := h.service.ListRoutes(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(routes)
}

func (h *GatewayHandler) GetRoute(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(503).JSON(fiber.Map{"error": "service unavailable"})
	}
	id := c.Params("id")
	route, err := h.service.GetRoute(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "route not found"})
	}
	return c.JSON(route)
}

func (h *GatewayHandler) UpdateRoute(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(503).JSON(fiber.Map{"error": "service unavailable"})
	}
	id := c.Params("id")
	var req models.RouteRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	route, err := h.service.UpdateRoute(c.Context(), id, &req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(route)
}

func (h *GatewayHandler) DeleteRoute(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(503).JSON(fiber.Map{"error": "service unavailable"})
	}
	id := c.Params("id")
	if err := h.service.DeleteRoute(c.Context(), id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(204)
}

func (h *GatewayHandler) ServiceHealth(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(503).JSON(fiber.Map{"error": "service unavailable"})
	}
	name := c.Params("service")
	health, err := h.service.GetServiceHealth(c.Context(), name)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(health)
}

func (h *GatewayHandler) ProxyRequest(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(503).JSON(fiber.Map{"error": "service unavailable"})
	}
	serviceName := c.Params("service")
	serviceInfo, err := h.service.GetService(c.Context(), serviceName)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "service not found"})
	}

	return c.Status(501).JSON(fiber.Map{
		"error":        "proxy not fully implemented",
		"service_name": serviceInfo.Name,
		"service_url":  serviceInfo.URL,
	})
}

func (h *GatewayHandler) HealthCheck(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(503).JSON(fiber.Map{"status": "unhealthy", "services": 0})
	}
	services, err := h.service.ListServices(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"status": "unhealthy"})
	}
	return c.JSON(fiber.Map{
		"status":   "healthy",
		"services": len(services),
	})
}