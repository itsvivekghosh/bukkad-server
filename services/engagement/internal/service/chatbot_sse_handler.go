package service

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/bhukkad/engagement/internal/service/live"
	"github.com/gofiber/fiber/v2"
)

type OrderLiveReplayStoreInterface interface {
	GetSince(ctx context.Context, key string, since int64) ([]live.OrderEvent, error)
}

type ChatbotSSEHandler struct {
	relay       live.OrderLiveRelay
	replayStore OrderLiveReplayStoreInterface
	
	mu            sync.RWMutex
	connections   map[string]map[string]*SSEConnection // sessionID -> connID -> connection
	heartbeatIntv time.Duration
}

type SSEConnection struct {
	ID       string
	Channel  string
	Key      string
	Messages chan string
	Done     chan struct{}
}

func NewChatbotSSEHandler(relay live.OrderLiveRelay, replayStore OrderLiveReplayStoreInterface) *ChatbotSSEHandler {
	return &ChatbotSSEHandler{
		relay:         relay,
		replayStore:   replayStore,
		connections:   make(map[string]map[string]*SSEConnection),
		heartbeatIntv: 30 * time.Second,
	}
}

func (h *ChatbotSSEHandler) HandleSSE(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	lastEventID := c.Get("Last-Event-ID")
	
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("Transfer-Encoding", "chunked")
	
	conn := &SSEConnection{
		ID:       fmt.Sprintf("conn-%d", time.Now().UnixNano()),
		Channel:  "chatbot",
		Key:      sessionID,
		Messages: make(chan string, 256),
		Done:     make(chan struct{}),
	}
	
	h.mu.Lock()
	if h.connections[sessionID] == nil {
		h.connections[sessionID] = make(map[string]*SSEConnection)
	}
	h.connections[sessionID][conn.ID] = conn
	h.mu.Unlock()
	
	defer func() {
		h.mu.Lock()
		delete(h.connections[sessionID], conn.ID)
		if len(h.connections[sessionID]) == 0 {
			delete(h.connections, sessionID)
		}
		h.mu.Unlock()
		close(conn.Done)
	}()
	
	conn.Messages <- "event: connected\ndata: {\"session_id\":\"" + sessionID + "\"}\n\n"
	
	if lastEventID != "" {
		if seq, err := strconv.ParseInt(lastEventID, 10, 64); err == nil {
			events, err := h.replayStore.GetSince(c.Context(), sessionID, seq)
			if err == nil {
				for _, event := range events {
					eventData, _ := json.Marshal(event)
					conn.Messages <- fmt.Sprintf("event: %s\ndata: %s\n\n", event.EventType, eventData)
				}
			}
		}
	}
	
	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		ticker := time.NewTicker(h.heartbeatIntv)
		defer ticker.Stop()
		
		for {
			select {
			case msg := <-conn.Messages:
				if _, err := w.WriteString(msg + "\n"); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			case <-conn.Done:
				return
			case <-ticker.C:
				if _, err := w.WriteString(": heartbeat\n\n"); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			case <-c.Context().Done():
				return
			}
		}
	})
	
	return nil
}

func (h *ChatbotSSEHandler) BroadcastToSession(sessionID, eventType string, payload map[string]interface{}) error {
	event := live.OrderLiveEvent{
		OrderID:   sessionID,
		EventType: eventType,
		Timestamp: time.Now().UnixMilli(),
		Payload:   payload,
	}
	return h.relay.Publish(context.Background(), event)
}

func (h *ChatbotSSEHandler) GetConnectionCount(sessionID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.connections[sessionID])
}