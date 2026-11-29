package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/bhukkad/engagement-go/internal/model"
	"github.com/bhukkad/engagement-go/internal/service"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/observability/metrics"
	"github.com/bhukkad/platform-go/v2/observability/tracing"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type ChatWebSocketHandler struct {
	service  *service.EngagementService
	authSvc  *auth.AuthService
	metrics  *metrics.Metrics
	tracer   *tracing.Tracer
	upgrader websocket.Upgrader
	clients  map[uuid.UUID]*Client
	mu       sync.RWMutex
}

type Client struct {
	ID       uuid.UUID
	UserID   uuid.UUID
	SessionID uuid.UUID
	Conn     *websocket.Conn
	Send     chan []byte
	mu       sync.Mutex
}

func NewChatWebSocketHandler(svc *service.EngagementService, authSvc *auth.AuthService, metrics *metrics.Metrics, tracer *tracing.Tracer) *ChatWebSocketHandler {
	return &ChatWebSocketHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				// Allow all origins for development - restrict in production
				return true
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		clients: make(map[uuid.UUID]*Client),
	}
}

func (h *ChatWebSocketHandler) RegisterRoutes(router *gin.RouterGroup) {
	ws := router.Group("/ws")
	ws.GET("/chat/:session_id", h.authSvc.AuthMiddleware(), h.HandleChatWebSocket)
}

func (h *ChatWebSocketHandler) HandleChatWebSocket(c *gin.Context) {
	sessionIDStr := c.Param("session_id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid session ID"})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	// Verify user has access to this session
	session, err := h.service.GetChatSession(c.Request.Context(), sessionID)
	if err != nil || session == nil {
		c.JSON(404, gin.H{"error": "session not found"})
		return
	}
	if session.UserID != userID {
		c.JSON(403, gin.H{"error": "access denied"})
		return
	}

	// Upgrade connection
conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			// h.tracer.RecordError(c.Request.Context(), err)
			return
		}

	client := &Client{
		ID:        uuid.New(),
		UserID:    userID,
		SessionID: sessionID,
		Conn:      conn,
		Send:      make(chan []byte, 256),
	}

	h.mu.Lock()
	h.clients[client.ID] = client
	h.mu.Unlock()

	// Start read and write pumps
	go client.writePump()
	go h.readPump(client)
}

func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				return
			}
		case <-time.After(60 * time.Second):
			// Heartbeat
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *ChatWebSocketHandler) readPump(client *Client) {
	defer func() {
		h.mu.Lock()
		delete(h.clients, client.ID)
		h.mu.Unlock()
		client.Conn.Close()
	}()

	client.Conn.SetReadLimit(512)
	client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	client.Conn.SetPongHandler(func(string) error {
		client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				fmt.Printf("WebSocket error: %v\n", err)
			}
			break
		}

		var msg model.ChatBotMessageRequest
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		// Set session ID from URL
		msg.SessionID = client.SessionID

		// Process message through service
		resp, err := h.service.ProcessChatMessage(context.Background(), &msg)
		if err != nil {
			continue
		}

		// Send response back
		response := map[string]interface{}{
			"type":       "message",
			"session_id": client.SessionID.String(),
			"message":    resp.Message,
			"confidence": resp.Confidence,
			"timestamp":  time.Now(),
		}

		data, _ := json.Marshal(response)
		select {
		case client.Send <- data:
		default:
			close(client.Send)
			return
		}
	}
}

// BroadcastToSession sends a message to all clients in a session
func (h *ChatWebSocketHandler) BroadcastToSession(sessionID uuid.UUID, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, client := range h.clients {
		if client.SessionID == sessionID {
			select {
			case client.Send <- message:
			default:
				close(client.Send)
			}
		}
	}
}

// GetActiveSessions returns all active sessions
func (h *ChatWebSocketHandler) GetActiveSessions() []uuid.UUID {
	h.mu.RLock()
	defer h.mu.RUnlock()

	sessions := make(map[uuid.UUID]bool)
	for _, client := range h.clients {
		sessions[client.SessionID] = true
	}

	result := make([]uuid.UUID, 0, len(sessions))
	for s := range sessions {
		result = append(result, s)
	}
	return result
}

// GetSessionClientCount returns the number of clients in a session
func (h *ChatWebSocketHandler) GetSessionClientCount(sessionID uuid.UUID) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	count := 0
	for _, client := range h.clients {
		if client.SessionID == sessionID {
			count++
		}
	}
	return count
}