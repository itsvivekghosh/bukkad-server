package order

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	
	"github.com/bhukkad/commerce/internal/service"
)

// OrderStreamController provides Server-Sent Events (SSE) for real-time order updates.
type OrderStreamController struct {
	orderService *service.OrderService
	logger       zerolog.Logger
	
	// Connection management
	connections map[string]map[chan []byte]bool
	connMutex   sync.RWMutex
	
	// Event publishing
	eventChan chan OrderStreamEvent
}

// OrderStreamEvent represents an event to be sent via SSE.
type OrderStreamEvent struct {
	OrderID   int64                  `json:"order_id"`
	EventType string                 `json:"event_type"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
}

// NewOrderStreamController creates a new OrderStreamController.
func NewOrderStreamController(orderService *service.OrderService) *OrderStreamController {
	ctrl := &OrderStreamController{
		orderService: orderService,
		logger:       zerolog.New(zerolog.ConsoleWriter{Out: zerolog.ConsoleWriter{Out: nil}.Out}).With().Str("component", "order_stream").Logger(),
		connections:  make(map[string]map[chan []byte]bool),
		connMutex:    sync.RWMutex{},
		eventChan:    make(chan OrderStreamEvent, 1000),
	}
	
	// Start event processor
	go ctrl.processEvents()
	
	return ctrl
}

// RegisterRoutes registers the SSE routes.
func (c *OrderStreamController) RegisterRoutes(router fiber.Router) {
	orders := router.Group("/orders")
	orders.Get("/:id/stream", c.StreamOrder)
	orders.Get("/stream", c.StreamCustomerOrders)
}

// StreamOrder streams real-time updates for a specific order via SSE.
// GET /api/v1/orders/:id/stream
func (c *OrderStreamController) StreamOrder(ctx *fiber.Ctx) error {
	orderID, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	// Verify order exists
	_, err = c.orderService.GetOrder(ctx.Context(), int64(orderID))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": "Order not found",
		})
	}

	// Set SSE headers
	ctx.Set("Content-Type", "text/event-stream")
	ctx.Set("Cache-Control", "no-cache")
	ctx.Set("Connection", "keep-alive")
	ctx.Set("X-Accel-Buffering", "no") // Disable nginx buffering

	// Create client channel
	clientChan := make(chan []byte, 100)
	connKey := fmt.Sprintf("order:%d", orderID)
	
	c.registerConnection(connKey, clientChan)
	defer c.unregisterConnection(connKey, clientChan)

	// Send initial connection event
	initialEvent := OrderStreamEvent{
		OrderID:   int64(orderID),
		EventType: "connected",
		Data: map[string]interface{}{
			"message":   "Connected to order stream",
			"order_id":  orderID,
		},
		Timestamp: time.Now(),
	}
	c.sendEvent(ctx, initialEvent)

	// Send current order state
	order, _ := c.orderService.GetOrder(ctx.Context(), int64(orderID))
	if order != nil {
		stateEvent := OrderStreamEvent{
			OrderID:   int64(orderID),
			EventType: "state",
			Data: map[string]interface{}{
				"order": order,
			},
			Timestamp: time.Now(),
		}
		c.sendEvent(ctx, stateEvent)
	}

	// Keep connection alive and handle client disconnect
	ctx.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		ticker := time.NewTicker(30 * time.Second) // Heartbeat
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Context().Done():
				c.logger.Debug().Int("order_id", orderID).Msg("Client disconnected")
				return
			case data, ok := <-clientChan:
				if !ok {
					return
				}
				if _, err := w.Write(data); err != nil {
					c.logger.Error().Err(err).Int("order_id", orderID).Msg("Failed to write SSE data")
					return
				}
				if err := w.Flush(); err != nil {
					c.logger.Error().Err(err).Int("order_id", orderID).Msg("Failed to flush SSE data")
					return
				}
			case <-ticker.C:
				// Send heartbeat
				heartbeat := []byte(":heartbeat\n\n")
				if _, err := w.Write(heartbeat); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			}
		}
	})

	return nil
}

// StreamCustomerOrders streams real-time updates for all orders of a customer.
// GET /api/v1/orders/stream?customer_id=123
func (c *OrderStreamController) StreamCustomerOrders(ctx *fiber.Ctx) error {
	customerID := ctx.QueryInt("customer_id")
	if customerID == 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "customer_id query parameter required",
		})
	}

	// Set SSE headers
	ctx.Set("Content-Type", "text/event-stream")
	ctx.Set("Cache-Control", "no-cache")
	ctx.Set("Connection", "keep-alive")
	ctx.Set("X-Accel-Buffering", "no")

	// Create client channel
	clientChan := make(chan []byte, 100)
	connKey := fmt.Sprintf("customer:%d", customerID)
	
	c.registerConnection(connKey, clientChan)
	defer c.unregisterConnection(connKey, clientChan)

	// Send initial connection event
	initialEvent := OrderStreamEvent{
		OrderID:   0,
		EventType: "connected",
		Data: map[string]interface{}{
			"message":      "Connected to customer orders stream",
			"customer_id":  customerID,
		},
		Timestamp: time.Now(),
	}
	c.sendEvent(ctx, initialEvent)

	// Send current orders
	orders, _ := c.orderService.ListOrdersByCustomer(ctx.Context(), int64(customerID), 0, 50)
	if orders != nil {
		stateEvent := OrderStreamEvent{
			OrderID:   0,
			EventType: "state",
			Data: map[string]interface{}{
				"orders": orders,
			},
			Timestamp: time.Now(),
		}
		c.sendEvent(ctx, stateEvent)
	}

	// Keep connection alive
	ctx.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Context().Done():
				c.logger.Debug().Int("customer_id", customerID).Msg("Client disconnected")
				return
			case data, ok := <-clientChan:
				if !ok {
					return
				}
				if _, err := w.Write(data); err != nil {
					c.logger.Error().Err(err).Int("customer_id", customerID).Msg("Failed to write SSE data")
					return
				}
				if err := w.Flush(); err != nil {
					c.logger.Error().Err(err).Int("customer_id", customerID).Msg("Failed to flush SSE data")
					return
				}
			case <-ticker.C:
				heartbeat := []byte(":heartbeat\n\n")
				if _, err := w.Write(heartbeat); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			}
		}
	})

	return nil
}

// registerConnection registers a new SSE connection.
func (c *OrderStreamController) registerConnection(key string, ch chan []byte) {
	c.connMutex.Lock()
	defer c.connMutex.Unlock()
	
	if c.connections[key] == nil {
		c.connections[key] = make(map[chan []byte]bool)
	}
	c.connections[key][ch] = true
	c.logger.Debug().Str("key", key).Int("total_connections", len(c.connections[key])).Msg("Registered SSE connection")
}

// unregisterConnection removes an SSE connection.
func (c *OrderStreamController) unregisterConnection(key string, ch chan []byte) {
	c.connMutex.Lock()
	defer c.connMutex.Unlock()
	
	if conns, ok := c.connections[key]; ok {
		delete(conns, ch)
		close(ch)
		if len(conns) == 0 {
			delete(c.connections, key)
		}
	}
	c.logger.Debug().Str("key", key).Msg("Unregistered SSE connection")
}

// sendEvent sends an event to a specific Fiber context.
func (c *OrderStreamController) sendEvent(ctx *fiber.Ctx, event OrderStreamEvent) {
	data, err := json.Marshal(event)
	if err != nil {
		c.logger.Error().Err(err).Msg("Failed to marshal SSE event")
		return
	}
	
	// SSE format: data: <json>\n\n
	sseData := fmt.Sprintf("data: %s\n\n", string(data))
	ctx.Context().Write([]byte(sseData))
}

// processEvents processes events from the event channel and broadcasts to connections.
func (c *OrderStreamController) processEvents() {
	for event := range c.eventChan {
		c.broadcastEvent(event)
	}
}

// broadcastEvent broadcasts an event to all relevant connections.
func (c *OrderStreamController) broadcastEvent(event OrderStreamEvent) {
	data, err := json.Marshal(event)
	if err != nil {
		c.logger.Error().Err(err).Msg("Failed to marshal event for broadcast")
		return
	}
	
	sseData := fmt.Sprintf("data: %s\n\n", string(data))
	
	// Determine which connections should receive this event
	var targetKeys []string
	if event.OrderID > 0 {
		targetKeys = append(targetKeys, fmt.Sprintf("order:%d", event.OrderID))
	}
	// Also broadcast to customer connections if we have customer ID in data
	if customerID, ok := event.Data["customer_id"].(int64); ok && customerID > 0 {
		targetKeys = append(targetKeys, fmt.Sprintf("customer:%d", customerID))
	}
	
	c.connMutex.RLock()
	defer c.connMutex.RUnlock()
	
	for _, key := range targetKeys {
		if conns, ok := c.connections[key]; ok {
			for ch := range conns {
				select {
				case ch <- []byte(sseData):
				default:
					// Channel full, skip this connection
					c.logger.Warn().Str("key", key).Msg("SSE channel full, dropping event")
				}
			}
		}
	}
}

// PublishOrderEvent publishes an order event to the stream.
// This can be called from other services when order state changes.
func (c *OrderStreamController) PublishOrderEvent(ctx context.Context, orderID int64, eventType string, data map[string]interface{}) {
	event := OrderStreamEvent{
		OrderID:   orderID,
		EventType: eventType,
		Data:      data,
		Timestamp: time.Now(),
	}
	
	select {
	case c.eventChan <- event:
	case <-ctx.Done():
	default:
		c.logger.Warn().Int64("order_id", orderID).Str("event_type", eventType).Msg("Event channel full, dropping event")
	}
}

// OrderStreamMiddleware creates middleware that injects the stream controller for event publishing.
func (c *OrderStreamController) OrderStreamMiddleware() fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		// Attach stream controller to context for use in handlers
		ctx.Locals("orderStream", c)
		return ctx.Next()
	}
}

// GetStreamStats returns statistics about active SSE connections.
func (c *OrderStreamController) GetStreamStats(ctx *fiber.Ctx) error {
	c.connMutex.RLock()
	defer c.connMutex.RUnlock()
	
	stats := make(map[string]int)
	total := 0
	for key, conns := range c.connections {
		stats[key] = len(conns)
		total += len(conns)
	}
	
	return ctx.JSON(fiber.Map{
		"total_connections": total,
		"by_key":            stats,
	})
}

// OrderStreamEventHandler is an interface for services to publish order events.
type OrderStreamEventHandler interface {
	PublishOrderEvent(ctx context.Context, orderID int64, eventType string, data map[string]interface{})
}

// Ensure OrderStreamController implements OrderStreamEventHandler.
var _ OrderStreamEventHandler = (*OrderStreamController)(nil)
