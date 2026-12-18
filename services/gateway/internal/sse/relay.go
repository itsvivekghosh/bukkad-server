package sse

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bhukkad/gateway/internal/redis"
	platformhttp "github.com/bhukkad/platform/http"
	"github.com/bhukkad/platform/logger"
	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	sseConnections = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gateway_sse_connections_active",
		Help: "Active SSE connections",
	}, []string{"pool", "service"})

	sseMessagesReceived = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_sse_messages_received_total",
		Help: "Total SSE messages received from upstream",
	}, []string{"service"})

	sseMessagesSent = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_sse_messages_sent_total",
		Help: "Total SSE messages sent to clients",
	}, []string{"service"})

	sseErrors = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_sse_errors_total",
		Help: "Total SSE errors",
	}, []string{"pool", "type"})

	sseReconnects = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_sse_reconnects_total",
		Help: "Total SSE reconnections",
	}, []string{"service"})

	sseLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "gateway_sse_message_latency_seconds",
		Help:    "SSE message latency from upstream to client",
		Buckets: []float64{.001, .005, .01, .05, .1, .5, 1, 5},
	}, []string{"service"})
)

// SSEEvent represents a Server-Sent Event
type SSEEvent struct {
	ID    string          `json:"id,omitempty"`
	Event string          `json:"event,omitempty"`
	Data  json.RawMessage `json:"data"`
	Retry int             `json:"retry,omitempty"`
}

// String returns the SSE formatted string
func (e *SSEEvent) String() string {
	var parts []string
	if e.ID != "" {
		parts = append(parts, fmt.Sprintf("id: %s", e.ID))
	}
	if e.Event != "" {
		parts = append(parts, fmt.Sprintf("event: %s", e.Event))
	}
	data, _ := json.Marshal(e.Data)
	parts = append(parts, fmt.Sprintf("data: %s", string(data)))
	if e.Retry > 0 {
		parts = append(parts, fmt.Sprintf("retry: %d", e.Retry))
	}
	return strings.Join(parts, "\n") + "\n\n"
}

// ClientConn represents a downstream client connection
type ClientConn struct {
	ID         string
	Context    context.Context
	Cancel     context.CancelFunc
	Writer     *bufio.Writer
	Response   *fiber.Ctx
	Service    string
	Channel    string
	Connected  time.Time
	LastEvent  time.Time
	EventsSent uint64
}

// UpstreamConn represents an upstream service connection
type UpstreamConn struct {
	ID          string
	Context     context.Context
	Cancel      context.CancelFunc
	Service     string
	URL         string
	Client      *http.Client
	Req         *http.Request
	Resp        *http.Response
	Reader      *bufio.Reader
	Connected   time.Time
	LastEvent   time.Time
	LastEventID string
	EventsRecv  uint64
	Reconnects  uint64
	Healthy     bool
	mu          sync.RWMutex
}

// DualPoolRelay manages two pools of SSE connections:
// - Upstream pool: connections to backend services
// - Downstream pool: connections to clients
type DualPoolRelay struct {
	redisClient *redis.Client
	logger      *logger.Logger
	config      DualPoolConfig

	// Upstream pool
	upstreamMu    sync.RWMutex
	upstreams     map[string]*UpstreamConn // service -> connection
	upstreamCount int32

	// Downstream pool
	downstreamMu    sync.RWMutex
	downstreams     map[string]*ClientConn // clientID -> connection
	downstreamCount int32

	// Message routing
	routesMu sync.RWMutex
	routes   map[string][]string // channel -> clientIDs

	// Lifecycle
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// DualPoolConfig holds configuration for the dual-pool relay
type DualPoolConfig struct {
	// Upstream settings
	UpstreamTimeout     time.Duration
	UpstreamMaxRetries  int
	UpstreamRetryDelay  time.Duration
	UpstreamHealthCheck time.Duration

	// Downstream settings
	DownstreamTimeout    time.Duration
	DownstreamHeartbeat  time.Duration
	DownstreamMaxClients int

	// General settings
	BufferSize         int
	MaxMessageSize     int
	EnableCompression  bool
	RedisChannelPrefix string
}

// DefaultDualPoolConfig returns default configuration
func DefaultDualPoolConfig() DualPoolConfig {
	return DualPoolConfig{
		UpstreamTimeout:      30 * time.Second,
		UpstreamMaxRetries:   3,
		UpstreamRetryDelay:   5 * time.Second,
		UpstreamHealthCheck:  10 * time.Second,
		DownstreamTimeout:    0, // No timeout for SSE
		DownstreamHeartbeat:  30 * time.Second,
		DownstreamMaxClients: 10000,
		BufferSize:           64 * 1024,
		MaxMessageSize:       1024 * 1024, // 1MB
		EnableCompression:    true,
		RedisChannelPrefix:   "sse:",
	}
}

// NewDualPoolRelay creates a new dual-pool SSE relay
func NewDualPoolRelay(redisClient *redis.Client, log *logger.Logger, cfg DualPoolConfig) *DualPoolRelay {
	ctx, cancel := context.WithCancel(context.Background())

	relay := &DualPoolRelay{
		redisClient: redisClient,
		logger:      log,
		config:      cfg,
		upstreams:   make(map[string]*UpstreamConn),
		downstreams: make(map[string]*ClientConn),
		routes:      make(map[string][]string),
		ctx:         ctx,
		cancel:      cancel,
	}

	return relay
}

// Start starts the relay
func (r *DualPoolRelay) Start() {
	r.wg.Add(1)
	go r.healthCheckLoop()
	r.wg.Add(1)
	go r.heartbeatLoop()
	r.wg.Add(1)
	go r.redisSubscriberLoop()
}

// Stop stops the relay gracefully
func (r *DualPoolRelay) Stop() {
	r.cancel()
	r.wg.Wait()

	// Close all upstream connections
	r.upstreamMu.Lock()
	for _, u := range r.upstreams {
		u.Cancel()
		if u.Resp != nil {
			u.Resp.Body.Close()
		}
	}
	r.upstreams = make(map[string]*UpstreamConn)
	r.upstreamMu.Unlock()

	// Close all downstream connections
	r.downstreamMu.Lock()
	for _, c := range r.downstreams {
		c.Cancel()
	}
	r.downstreams = make(map[string]*ClientConn)
	r.downstreamMu.Unlock()
}

// ConnectUpstream establishes a connection to an upstream SSE endpoint
func (r *DualPoolRelay) ConnectUpstream(service, url string) error {
	r.upstreamMu.Lock()
	defer r.upstreamMu.Unlock()

	// Close existing connection if any
	if existing, ok := r.upstreams[service]; ok {
		existing.Cancel()
		if existing.Resp != nil {
			existing.Resp.Body.Close()
		}
	}

	ctx, cancel := context.WithCancel(r.ctx)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		cancel()
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("X-Forwarded-For", "gateway")

	client := &http.Client{
		Timeout:   0, // No timeout for streaming
		Transport: platformhttp.GetSSETransport(),
	}

	resp, err := client.Do(req)
	if err != nil {
		cancel()
		sseErrors.WithLabelValues("upstream", "connect").Inc()
		return fmt.Errorf("failed to connect to upstream: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		cancel()
		sseErrors.WithLabelValues("upstream", "status").Inc()
		return fmt.Errorf("upstream returned status: %d", resp.StatusCode)
	}

	upstream := &UpstreamConn{
		ID:        fmt.Sprintf("%s-%d", service, time.Now().UnixNano()),
		Context:   ctx,
		Cancel:    cancel,
		Service:   service,
		URL:       url,
		Client:    client,
		Req:       req,
		Resp:      resp,
		Reader:    bufio.NewReaderSize(resp.Body, r.config.BufferSize),
		Connected: time.Now(),
		Healthy:   true,
	}

	r.upstreams[service] = upstream
	atomic.AddInt32(&r.upstreamCount, 1)
	sseConnections.WithLabelValues("upstream", service).Inc()

	// Start reading from upstream
	r.wg.Add(1)
	go r.readUpstream(upstream)

	r.logger.InfoContext(ctx, "upstream connected", "service", service, "url", url)
	return nil
}

// readUpstream reads events from upstream and distributes to clients
func (r *DualPoolRelay) readUpstream(u *UpstreamConn) {
	defer r.wg.Done()
	defer func() {
		u.mu.Lock()
		u.Healthy = false
		u.mu.Unlock()
	}()

	// Use a deadline timer instead of SetReadDeadline
	deadlineTimer := time.NewTimer(r.config.UpstreamTimeout)
	if r.config.UpstreamTimeout == 0 {
		deadlineTimer.Stop()
	}
	defer deadlineTimer.Stop()

	for {
		select {
		case <-u.Context.Done():
			return
		case <-r.ctx.Done():
			return
		case <-deadlineTimer.C:
			// Timeout - attempt reconnect
			if r.attemptReconnect(u) {
				deadlineTimer.Reset(r.config.UpstreamTimeout)
				continue
			}
			return
		default:
		}

		line, err := u.Reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				r.logger.WarnContext(u.Context, "upstream connection closed", "service", u.Service)
			} else {
				r.logger.ErrorContext(u.Context, "upstream read error", "service", u.Service, "error", err)
				sseErrors.WithLabelValues("upstream", "read").Inc()
			}

			// Attempt reconnect
			if r.attemptReconnect(u) {
				continue
			}
			return
		}

		// Reset deadline timer
		if r.config.UpstreamTimeout > 0 {
			deadlineTimer.Reset(r.config.UpstreamTimeout)
		}

		u.mu.Lock()
		u.LastEvent = time.Now()
		u.EventsRecv++
		u.mu.Unlock()

		// Parse SSE event
		event := r.parseSSEEvent(line, u.Reader)
		if event == nil {
			continue
		}

		// Track last event ID for reconnection
		if event.ID != "" {
			u.mu.Lock()
			u.LastEventID = event.ID
			u.mu.Unlock()
		}

		sseMessagesReceived.WithLabelValues(u.Service).Inc()

		// Route to downstream clients
		r.routeEvent(u.Service, event)
	}
}

// parseSSEEvent parses an SSE event from the reader
func (r *DualPoolRelay) parseSSEEvent(firstLine []byte, reader *bufio.Reader) *SSEEvent {
	event := &SSEEvent{}

	// Process first line
	line := string(firstLine)
	line = strings.TrimSuffix(line, "\n")
	if line == "" {
		return nil
	}

	if strings.HasPrefix(line, "id:") {
		event.ID = strings.TrimSpace(strings.TrimPrefix(line, "id:"))
	} else if strings.HasPrefix(line, "event:") {
		event.Event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
	} else if strings.HasPrefix(line, "data:") {
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		event.Data = json.RawMessage(data)
	} else if strings.HasPrefix(line, "retry:") {
		fmt.Sscanf(strings.TrimPrefix(line, "retry:"), "%d", &event.Retry)
	} else if line == ":" || strings.HasPrefix(line, ":") {
		// Comment line, ignore
		return nil
	}

	// Read remaining lines
	for {
		lineBytes, err := reader.ReadBytes('\n')
		if err != nil {
			break
		}
		line = string(lineBytes)
		line = strings.TrimSuffix(line, "\n")
		if line == "" {
			// End of event
			break
		}

		if strings.HasPrefix(line, "id:") {
			event.ID = strings.TrimSpace(strings.TrimPrefix(line, "id:"))
		} else if strings.HasPrefix(line, "event:") {
			event.Event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") {
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if len(event.Data) > 0 {
				// Append to existing data
				var existing interface{}
				json.Unmarshal(event.Data, &existing)
				event.Data = append(event.Data, '\n')
				event.Data = append(event.Data, data...)
			} else {
				event.Data = json.RawMessage(data)
			}
		} else if strings.HasPrefix(line, "retry:") {
			fmt.Sscanf(strings.TrimPrefix(line, "retry:"), "%d", &event.Retry)
		}
	}

	// Validate message size
	if len(event.String()) > r.config.MaxMessageSize {
		r.logger.WarnContext(r.ctx, "message too large", "size", len(event.String()), "max", r.config.MaxMessageSize)
		sseErrors.WithLabelValues("upstream", "size").Inc()
		return nil
	}

	return event
}

// routeEvent routes an event to all subscribed downstream clients
func (r *DualPoolRelay) routeEvent(service string, event *SSEEvent) {
	channel := r.getChannel(service, event.Event)
	eventStr := event.String()

	r.routesMu.RLock()
	clientIDs, ok := r.routes[channel]
	r.routesMu.RUnlock()

	if !ok {
		return
	}

	start := time.Now()
	sent := 0

	r.downstreamMu.RLock()
	for _, clientID := range clientIDs {
		if client, ok := r.downstreams[clientID]; ok {
			select {
			case <-client.Context.Done():
				continue
			default:
			}

			_, err := client.Writer.WriteString(eventStr)
			if err != nil {
				r.logger.ErrorContext(client.Context, "failed to write to client", "client", clientID, "error", err)
				sseErrors.WithLabelValues("downstream", "write").Inc()
				continue
			}

			err = client.Writer.Flush()
			if err != nil {
				r.logger.ErrorContext(client.Context, "failed to flush to client", "client", clientID, "error", err)
				sseErrors.WithLabelValues("downstream", "flush").Inc()
				continue
			}

			atomic.AddUint64(&client.EventsSent, 1)
			client.LastEvent = time.Now()
			sent++
		}
	}
	r.downstreamMu.RUnlock()

	sseMessagesSent.WithLabelValues(service).Add(float64(sent))
	sseLatency.WithLabelValues(service).Observe(time.Since(start).Seconds())
}

// getChannel returns the routing channel for a service and event type
func (r *DualPoolRelay) getChannel(service, eventType string) string {
	if eventType == "" {
		return service + ":default"
	}
	return service + ":" + eventType
}

// RegisterClient registers a downstream client for a service/channel
func (r *DualPoolRelay) RegisterClient(c *fiber.Ctx, service, channel string) (string, error) {
	// Check max clients
	if atomic.LoadInt32(&r.downstreamCount) >= int32(r.config.DownstreamMaxClients) {
		return "", fmt.Errorf("max clients reached")
	}

	clientID := fmt.Sprintf("%s-%s-%d", service, channel, time.Now().UnixNano())
	ctx, cancel := context.WithCancel(r.ctx)

	// Set SSE headers
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no") // Disable nginx buffering

	writer := bufio.NewWriterSize(c.Response().BodyWriter(), r.config.BufferSize)

	client := &ClientConn{
		ID:        clientID,
		Context:   ctx,
		Cancel:    cancel,
		Writer:    writer,
		Response:  c,
		Service:   service,
		Channel:   channel,
		Connected: time.Now(),
		LastEvent: time.Now(),
	}

	r.downstreamMu.Lock()
	r.downstreams[clientID] = client
	atomic.AddInt32(&r.downstreamCount, 1)
	r.downstreamMu.Unlock()

	// Register route
	fullChannel := r.getChannel(service, channel)
	r.routesMu.Lock()
	r.routes[fullChannel] = append(r.routes[fullChannel], clientID)
	r.routesMu.Unlock()

	sseConnections.WithLabelValues("downstream", service).Inc()

	// Send initial connection event
	connEvent := &SSEEvent{
		Event: "connected",
		Data:  json.RawMessage(fmt.Sprintf(`{"client_id":"%s","service":"%s","channel":"%s"}`, clientID, service, channel)),
	}
	_, _ = writer.WriteString(connEvent.String())
	_ = writer.Flush()

	r.logger.InfoContext(ctx, "client connected", "client", clientID, "service", service, "channel", channel)
	return clientID, nil
}

// UnregisterClient unregisters a downstream client
func (r *DualPoolRelay) UnregisterClient(clientID string) {
	r.downstreamMu.Lock()
	client, ok := r.downstreams[clientID]
	if ok {
		delete(r.downstreams, clientID)
		atomic.AddInt32(&r.downstreamCount, -1)
		client.Cancel()
	}
	r.downstreamMu.Unlock()

	if !ok {
		return
	}

	// Remove from routes
	r.routesMu.Lock()
	fullChannel := r.getChannel(client.Service, client.Channel)
	clients := r.routes[fullChannel]
	for i, id := range clients {
		if id == clientID {
			r.routes[fullChannel] = append(clients[:i], clients[i+1:]...)
			break
		}
	}
	if len(r.routes[fullChannel]) == 0 {
		delete(r.routes, fullChannel)
	}
	r.routesMu.Unlock()

	sseConnections.WithLabelValues("downstream", client.Service).Dec()
	r.logger.InfoContext(r.ctx, "client disconnected", "client", clientID, "service", client.Service)
}

// attemptReconnect attempts to reconnect an upstream connection
func (r *DualPoolRelay) attemptReconnect(u *UpstreamConn) bool {
	if u.Reconnects >= uint64(r.config.UpstreamMaxRetries) {
		r.logger.ErrorContext(r.ctx, "max retries exceeded for upstream", "service", u.Service)
		sseErrors.WithLabelValues("upstream", "max_retries").Inc()
		return false
	}

	u.mu.Lock()
	u.Reconnects++
	u.mu.Unlock()

	sseReconnects.WithLabelValues(u.Service).Inc()
	r.logger.InfoContext(r.ctx, "attempting upstream reconnect", "service", u.Service, "attempt", u.Reconnects)

	select {
	case <-time.After(r.config.UpstreamRetryDelay):
	case <-r.ctx.Done():
		return false
	}

	// Create new connection
	ctx, cancel := context.WithCancel(r.ctx)
	req, err := http.NewRequestWithContext(ctx, "GET", u.URL, nil)
	if err != nil {
		cancel()
		return false
	}

	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Connection", "keep-alive")
	if u.EventsRecv > 0 && u.LastEventID != "" {
		req.Header.Set("Last-Event-ID", u.LastEventID)
	}

	resp, err := u.Client.Do(req)
	if err != nil {
		cancel()
		return r.attemptReconnect(u)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		cancel()
		return r.attemptReconnect(u)
	}

	// Replace connection
	if u.Resp != nil {
		u.Resp.Body.Close()
	}

	u.mu.Lock()
	u.Context = ctx
	u.Cancel = cancel
	u.Req = req
	u.Resp = resp
	u.Reader = bufio.NewReaderSize(resp.Body, r.config.BufferSize)
	u.Healthy = true
	u.Connected = time.Now()
	u.mu.Unlock()

	r.logger.InfoContext(r.ctx, "upstream reconnected", "service", u.Service)
	return true
}

// healthCheckLoop periodically checks upstream health
func (r *DualPoolRelay) healthCheckLoop() {
	defer r.wg.Done()
	ticker := time.NewTicker(r.config.UpstreamHealthCheck)
	defer ticker.Stop()

	for {
		select {
		case <-r.ctx.Done():
			return
		case <-ticker.C:
			r.checkUpstreamHealth()
		}
	}
}

func (r *DualPoolRelay) checkUpstreamHealth() {
	r.upstreamMu.RLock()
	upstreams := make([]*UpstreamConn, 0, len(r.upstreams))
	for _, u := range r.upstreams {
		upstreams = append(upstreams, u)
	}
	r.upstreamMu.RUnlock()

	for _, u := range upstreams {
		u.mu.RLock()
		healthy := u.Healthy
		lastEvent := u.LastEvent
		u.mu.RUnlock()

		if !healthy || time.Since(lastEvent) > r.config.UpstreamHealthCheck*2 {
			r.logger.WarnContext(r.ctx, "upstream health check failed", "service", u.Service)
			_ = r.attemptReconnect(u)
		}
	}
}

// heartbeatLoop sends heartbeat to downstream clients
func (r *DualPoolRelay) heartbeatLoop() {
	defer r.wg.Done()
	ticker := time.NewTicker(r.config.DownstreamHeartbeat)
	defer ticker.Stop()

	for {
		select {
		case <-r.ctx.Done():
			return
		case <-ticker.C:
			r.sendHeartbeats()
		}
	}
}

func (r *DualPoolRelay) sendHeartbeats() {
	heartbeatEvent := &SSEEvent{
		Event: "heartbeat",
		Data:  json.RawMessage(fmt.Sprintf(`{"timestamp":%d}`, time.Now().Unix())),
	}
	eventStr := heartbeatEvent.String()

	r.downstreamMu.RLock()
	clients := make([]*ClientConn, 0, len(r.downstreams))
	for _, c := range r.downstreams {
		clients = append(clients, c)
	}
	r.downstreamMu.RUnlock()

	for _, client := range clients {
		select {
		case <-client.Context.Done():
			continue
		default:
		}

		_, err := client.Writer.WriteString(eventStr)
		if err != nil {
			r.logger.ErrorContext(client.Context, "heartbeat write failed", "client", client.ID, "error", err)
			continue
		}

		err = client.Writer.Flush()
		if err != nil {
			r.logger.ErrorContext(client.Context, "heartbeat flush failed", "client", client.ID, "error", err)
			continue
		}
	}
}

// redisSubscriberLoop subscribes to Redis channels for cross-instance event distribution
func (r *DualPoolRelay) redisSubscriberLoop() {
	defer r.wg.Done()

	ctx := r.ctx

	// Skip if redis client is not available (e.g., in tests)
	if r.redisClient == nil || r.redisClient.Client == nil {
		<-ctx.Done()
		return
	}

	pubsub := r.redisClient.Client.Subscribe(ctx, r.config.RedisChannelPrefix+"*")
	defer pubsub.Close()

	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}

			// Parse and route message
			var event SSEEvent
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				r.logger.ErrorContext(ctx, "failed to parse redis message", "error", err)
				continue
			}

			// Extract service from channel
			channel := strings.TrimPrefix(msg.Channel, r.config.RedisChannelPrefix)
			parts := strings.SplitN(channel, ":", 2)
			if len(parts) > 0 {
				r.routeEvent(parts[0], &event)
			}
		}
	}
}

// PublishEvent publishes an event to Redis for cross-instance distribution
func (r *DualPoolRelay) PublishEvent(ctx context.Context, service, eventType string, data interface{}) error {
	if r.redisClient == nil || r.redisClient.Client == nil {
		return nil // Skip publishing if redis is not available (e.g., in tests)
	}
	event := &SSEEvent{
		Event: eventType,
		Data:  mustMarshal(data),
	}
	channel := r.config.RedisChannelPrefix + r.getChannel(service, eventType)
	return r.redisClient.Client.Publish(ctx, channel, mustMarshal(event)).Err()
}

func mustMarshal(v interface{}) json.RawMessage {
	data, _ := json.Marshal(v)
	return data
}

// GetStats returns relay statistics
func (r *DualPoolRelay) GetStats() RelayStats {
	r.upstreamMu.RLock()
	upstreamCount := len(r.upstreams)
	r.upstreamMu.RUnlock()

	r.downstreamMu.RLock()
	downstreamCount := len(r.downstreams)
	r.downstreamMu.RUnlock()

	return RelayStats{
		UpstreamConnections:   upstreamCount,
		DownstreamConnections: downstreamCount,
	}
}

// RelayStats holds relay statistics
type RelayStats struct {
	UpstreamConnections   int `json:"upstream_connections"`
	DownstreamConnections int `json:"downstream_connections"`
}

// SSEHandler creates a Fiber handler for SSE endpoints
func (r *DualPoolRelay) SSEHandler(service, channel string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Register client
		clientID, err := r.RegisterClient(c, service, channel)
		if err != nil {
			return pmiddleware.RespondError(c, fiber.StatusServiceUnavailable, err)
		}

		// Set up cleanup on disconnect using Fiber's context
		c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
			// This is called when the response is being written
		})

		// Use a simple approach: wait for context done
		// In Fiber, we can't easily hook into connection close, so we use the context
		<-c.Context().Done()
		r.UnregisterClient(clientID)
		return nil
	}
}
func envIntOr(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
			return n
		}
	}
	return def
}
