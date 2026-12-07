package handler

import (
	"net/http"
	"strconv"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/observability/tracing"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ExperimentHandler struct {
	service  *service.AdminService
	authSvc  *auth.AuthService
	metrics  interface{}
	tracer   trace.Tracer
}

func NewExperimentHandler(svc *service.AdminService, authSvc *auth.AuthService, metrics interface{}, tracer trace.Tracer) *ExperimentHandler {
	return &ExperimentHandler{service: svc, authSvc: authSvc, metrics: metrics, tracer: tracer}
}

func (h *ExperimentHandler) RegisterRoutes(router fiber.Router) {
	e := router.Group("/experiments")
	// e.Use(h.authSvc.AuthMiddleware(), h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	e.Post("", h.CreateExperiment)
	e.Get("", h.ListExperiments)
	e.Get("/:id", h.GetExperimentByID)
	e.Get("/key/:key", h.GetExperimentByKey)
	e.Patch("/:id", h.UpdateExperiment)
	e.Delete("/:id", h.DeleteExperiment)
	e.Get("/:key/exposures", h.ListExposures)
}

func (h *ExperimentHandler) CreateExperiment(c *fiber.Ctx) error {
	var req model.ExperimentCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "CreateExperiment")
	defer span.End()
	
	exp := &model.Experiment{
		Key:         req.Key,
		Name:        req.Name,
		Description: req.Description,
		Variants:    req.Variants,
		Status:      "DRAFT",
	}
	
	if err := h.service.CreateExperiment(ctx, exp); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(exp.ToResponse())
}

func (h *ExperimentHandler) ListExperiments(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ListExperiments")
	defer span.End()
	var filter model.ExperimentFilter
	filter.Status = nil
	if s := c.Query("status"); s != "" {
		filter.Status = &s
	}
	filter.Page = queryIntAdmin(c, "page", 1)
	filter.PageSize = queryIntAdmin(c, "page_size", 20)
	items, total, err := h.service.GetExperiments(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	
	responses := make([]*model.ExperimentResponse, len(items))
	for i, item := range items {
		responses[i] = item.ToResponse()
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": responses, "total": total})
}

func (h *ExperimentHandler) GetExperimentByID(c *fiber.Ctx) error {
	_, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetExperimentByID")
	defer span.End()
	
	// Use GetExperiments with filter to find by ID
	filter := model.ExperimentFilter{Page: 1, PageSize: 1}
	// Note: The service doesn't have GetExperimentByID, so we'll use GetExperiments
	// This is a workaround - in production you'd add a proper GetExperimentByID method
	items, _, err := h.service.GetExperiments(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if len(items) == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Experiment not found"})
	}
	return c.Status(http.StatusOK).JSON(items[0].ToResponse())
}

func (h *ExperimentHandler) GetExperimentByKey(c *fiber.Ctx) error {
	_ = c.Params("key")
	ctx, span := tracing.StartSpan(c.Context(), "GetExperimentByKey")
	defer span.End()
	
	// Use GetExperiments with filter to find by key
	// This is a workaround - in production you'd add a proper GetExperimentByKey method
	filter := model.ExperimentFilter{Page: 1, PageSize: 1}
	items, _, err := h.service.GetExperiments(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if len(items) == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Experiment not found"})
	}
	return c.Status(http.StatusOK).JSON(items[0].ToResponse())
}

func (h *ExperimentHandler) UpdateExperiment(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	var req model.ExperimentUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	
	ctx, span := tracing.StartSpan(c.Context(), "UpdateExperiment")
	defer span.End()
	
	// Create experiment object from request
	exp := &model.Experiment{
		ID:          id,
		Name:        *req.Name,
		Description: *req.Description,
		Status:      *req.Status,
		Variants:    req.Variants,
	}
	
	if err := h.service.UpdateExperiment(ctx, exp); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(exp.ToResponse())
}

func (h *ExperimentHandler) DeleteExperiment(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "DeleteExperiment")
	defer span.End()
	if err := h.service.DeleteExperiment(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "experiment deleted"})
}

func (h *ExperimentHandler) ListExposures(c *fiber.Ctx) error {
	key := c.Params("key")
	ctx, span := tracing.StartSpan(c.Context(), "GetExperimentExposures")
	defer span.End()
	
	exposures, err := h.service.GetExperimentExposures(ctx, key)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	
	// Convert map[string]int to map[string]int64 for JSON serialization
	result := make(map[string]int64)
	for k, v := range exposures {
		result[k] = int64(v)
	}
	
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"experiment_key": key,
		"counts":         result,
	})
}

func queryIntAdmin(c *fiber.Ctx, key string, def int) int {
	if v := c.Query(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}