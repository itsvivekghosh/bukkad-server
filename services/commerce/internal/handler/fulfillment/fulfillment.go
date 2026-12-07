package fulfillment

import (
	fulfillment_domain "github.com/bhukkad/commerce/internal/domain/fulfillment"
	fulfillment_repo "github.com/bhukkad/commerce/internal/repository/fulfillment"
	fulfillment_service "github.com/bhukkad/commerce/internal/service/fulfillment"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	svc *fulfillment_service.Service
}

func New(svc *fulfillment_service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	fulfillments := router.Group("/fulfillments")
	fulfillments.Post("/", h.CreateFulfillment)
	fulfillments.Get("/:id", h.GetFulfillment)
	fulfillments.Get("/order/:orderID", h.GetFulfillmentByOrderID)
	fulfillments.Patch("/:id", h.UpdateFulfillment)
	fulfillments.Post("/:id/assign", h.AssignAgent)
	fulfillments.Post("/:id/pickup", h.MarkPickedUp)
	fulfillments.Post("/:id/deliver", h.MarkDelivered)
	fulfillments.Post("/:id/cancel", h.CancelFulfillment)
	fulfillments.Get("/", h.ListFulfillments)

	addresses := router.Group("/delivery-addresses")
	addresses.Post("/", h.CreateDeliveryAddress)
	addresses.Get("/:id", h.GetDeliveryAddress)
	addresses.Get("/customer/:customerID", h.ListDeliveryAddresses)

	tracking := router.Group("/tracking")
	tracking.Post("/", h.CreateShipmentTracking)
	tracking.Get("/:id", h.GetShipmentTracking)
	tracking.Patch("/:id", h.UpdateShipmentTracking)
	tracking.Post("/:id/events", h.AddTrackingEvent)
}

type CreateFulfillmentRequest struct {
	OrderID            int64  `json:"order_id" validate:"required"`
	CustomerID         int64  `json:"customer_id" validate:"required"`
	RestaurantID       int64  `json:"restaurant_id" validate:"required"`
	Type               string `json:"type" validate:"required"`
	DeliveryAddressID  *int64 `json:"delivery_address_id,omitempty"`
	AgentID            *int64 `json:"agent_id,omitempty"`
}

func (h *Handler) CreateFulfillment(c *fiber.Ctx) error {
	var req CreateFulfillmentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	fulfillmentReq := &fulfillment_domain.FulfillmentCreateRequest{
		OrderID:           req.OrderID,
		CustomerID:        req.CustomerID,
		RestaurantID:      req.RestaurantID,
		Type:              fulfillment_domain.FulfillmentType(req.Type),
		DeliveryAddressID: req.DeliveryAddressID,
		AgentID:           req.AgentID,
	}

	resp, err := h.svc.CreateFulfillment(c.Context(), fulfillmentReq)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(resp)
}

func (h *Handler) GetFulfillment(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid fulfillment ID"})
	}

	resp, err := h.svc.GetFulfillment(c.Context(), int64(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Fulfillment not found"})
	}

	return c.JSON(resp)
}

func (h *Handler) GetFulfillmentByOrderID(c *fiber.Ctx) error {
	orderID, err := c.ParamsInt("orderID")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}

	resp, err := h.svc.GetFulfillmentByOrderID(c.Context(), int64(orderID))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Fulfillment not found for order"})
	}

	return c.JSON(resp)
}

type UpdateFulfillmentRequest struct {
	Status  *string `json:"status,omitempty"`
	AgentID *int64  `json:"agent_id,omitempty"`
}

func (h *Handler) UpdateFulfillment(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid fulfillment ID"})
	}

	var req UpdateFulfillmentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	var status *fulfillment_domain.FulfillmentStatus
	if req.Status != nil {
		s := fulfillment_domain.FulfillmentStatus(*req.Status)
		status = &s
	}

	updateReq := &fulfillment_domain.FulfillmentUpdateRequest{
		Status:  status,
		AgentID: req.AgentID,
	}

	resp, err := h.svc.UpdateFulfillment(c.Context(), int64(id), updateReq)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *Handler) AssignAgent(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid fulfillment ID"})
	}

	type AssignRequest struct {
		AgentID int64 `json:"agent_id" validate:"required"`
	}
	var req AssignRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	resp, err := h.svc.AssignAgent(c.Context(), int64(id), req.AgentID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *Handler) MarkPickedUp(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid fulfillment ID"})
	}

	resp, err := h.svc.MarkPickedUp(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *Handler) MarkDelivered(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid fulfillment ID"})
	}

	resp, err := h.svc.MarkDelivered(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *Handler) CancelFulfillment(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid fulfillment ID"})
	}

	type CancelRequest struct {
		Reason string `json:"reason"`
	}
	var req CancelRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.CancelFulfillment(c.Context(), int64(id), req.Reason); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Fulfillment cancelled"})
}

func (h *Handler) ListFulfillments(c *fiber.Ctx) error {
	filter := fulfillment_repo.FulfillmentFilter{}

	if customerID := c.QueryInt("customer_id"); customerID > 0 {
		cid := int64(customerID)
		filter.CustomerID = &cid
	}
	if restaurantID := c.QueryInt("restaurant_id"); restaurantID > 0 {
		rid := int64(restaurantID)
		filter.RestaurantID = &rid
	}
	if agentID := c.QueryInt("agent_id"); agentID > 0 {
		aid := int64(agentID)
		filter.AgentID = &aid
	}
	if status := c.Query("status"); status != "" {
		s := fulfillment_domain.FulfillmentStatus(status)
		filter.Status = &s
	}
	if ftype := c.Query("type"); ftype != "" {
		t := fulfillment_domain.FulfillmentType(ftype)
		filter.Type = &t
	}
	filter.Limit = c.QueryInt("limit", 20)
	filter.Offset = c.QueryInt("offset", 0)

	fulfillments, err := h.svc.ListFulfillments(c.Context(), filter)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fulfillments)
}

type CreateDeliveryAddressRequest struct {
	CustomerID   int64   `json:"customer_id" validate:"required"`
	Label        string  `json:"label" validate:"required"`
	AddressLine1 string  `json:"address_line1" validate:"required"`
	AddressLine2 string  `json:"address_line2,omitempty"`
	City         string  `json:"city" validate:"required"`
	State        string  `json:"state" validate:"required"`
	PostalCode   string  `json:"postal_code" validate:"required"`
	Country      string  `json:"country" validate:"required"`
	Latitude     float64 `json:"latitude" validate:"required"`
	Longitude    float64 `json:"longitude" validate:"required"`
	IsDefault    bool    `json:"is_default"`
}

func (h *Handler) CreateDeliveryAddress(c *fiber.Ctx) error {
	var req CreateDeliveryAddressRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	addr := &fulfillment_domain.DeliveryAddress{
		CustomerID:   req.CustomerID,
		Label:        req.Label,
		AddressLine1: req.AddressLine1,
		AddressLine2: req.AddressLine2,
		City:         req.City,
		State:        req.State,
		PostalCode:   req.PostalCode,
		Country:      req.Country,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		IsDefault:    req.IsDefault,
	}

	created, err := h.svc.CreateDeliveryAddress(c.Context(), addr)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(created)
}

func (h *Handler) GetDeliveryAddress(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid address ID"})
	}

	addr, err := h.svc.GetDeliveryAddress(c.Context(), int64(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Address not found"})
	}

	return c.JSON(addr)
}

func (h *Handler) ListDeliveryAddresses(c *fiber.Ctx) error {
	customerID, err := c.ParamsInt("customerID")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid customer ID"})
	}

	addresses, err := h.svc.ListDeliveryAddresses(c.Context(), int64(customerID))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(addresses)
}

type CreateTrackingRequest struct {
	FulfillmentID  int64  `json:"fulfillment_id" validate:"required"`
	TrackingNumber string `json:"tracking_number" validate:"required"`
	Carrier        string `json:"carrier" validate:"required"`
}

func (h *Handler) CreateShipmentTracking(c *fiber.Ctx) error {
	var req CreateTrackingRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	trackingReq := &fulfillment_domain.ShipmentTrackingCreateRequest{
		FulfillmentID:  req.FulfillmentID,
		TrackingNumber: req.TrackingNumber,
		Carrier:        req.Carrier,
	}

	tracking, err := h.svc.CreateShipmentTracking(c.Context(), trackingReq)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(tracking)
}

func (h *Handler) GetShipmentTracking(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid tracking ID"})
	}

	tracking, err := h.svc.GetShipmentTracking(c.Context(), int64(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Tracking not found"})
	}

	return c.JSON(tracking)
}

type UpdateTrackingRequest struct {
	Status string `json:"status,omitempty"`
	Event  *struct {
		Status      string `json:"status" validate:"required"`
		Location    string `json:"location,omitempty"`
		Description string `json:"description" validate:"required"`
	} `json:"event,omitempty"`
}

func (h *Handler) UpdateShipmentTracking(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid tracking ID"})
	}

	var req UpdateTrackingRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	updateReq := &fulfillment_domain.ShipmentTrackingUpdateRequest{
		Status: req.Status,
	}
	if req.Event != nil {
		updateReq.Event = fulfillment_domain.TrackingEventRequest{
			Status:      req.Event.Status,
			Location:    req.Event.Location,
			Description: req.Event.Description,
		}
	}

	tracking, err := h.svc.UpdateShipmentTracking(c.Context(), int64(id), updateReq)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(tracking)
}

func (h *Handler) AddTrackingEvent(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid tracking ID"})
	}

	var req fulfillment_domain.TrackingEventRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	event, err := h.svc.AddTrackingEvent(c.Context(), int64(id), &req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(event)
}