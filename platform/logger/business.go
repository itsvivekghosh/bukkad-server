package logger

import (
	"context"
	"fmt"
	"time"
)

// BusinessEventType represents common business event types
type BusinessEventType string

const (
	// Order events
	EventOrderCreated    BusinessEventType = "order.created"
	EventOrderUpdated    BusinessEventType = "order.updated"
	EventOrderCancelled  BusinessEventType = "order.cancelled"
	EventOrderCompleted  BusinessEventType = "order.completed"
	EventOrderRefunded   BusinessEventType = "order.refunded"
	
	// Payment events
	EventPaymentInitiated BusinessEventType = "payment.initiated"
	EventPaymentCompleted BusinessEventType = "payment.completed"
	EventPaymentFailed    BusinessEventType = "payment.failed"
	EventPaymentRefunded  BusinessEventType = "payment.refunded"
	EventPaymentDisputed  BusinessEventType = "payment.disputed"
	
	// User events
	EventUserRegistered   BusinessEventType = "user.registered"
	EventUserLoggedIn     BusinessEventType = "user.logged_in"
	EventUserLoggedOut    BusinessEventType = "user.logged_out"
	EventUserUpdated      BusinessEventType = "user.updated"
	EventUserDeleted      BusinessEventType = "user.deleted"
	EventUserVerified     BusinessEventType = "user.verified"
	EventPasswordChanged  BusinessEventType = "password.changed"
	EventMFAEnabled       BusinessEventType = "mfa.enabled"
	EventMFADisabled      BusinessEventType = "mfa.disabled"
	
	// Inventory events
	EventInventoryReserved   BusinessEventType = "inventory.reserved"
	EventInventoryReleased   BusinessEventType = "inventory.released"
	EventInventoryAdjusted   BusinessEventType = "inventory.adjusted"
	EventLowStockAlert       BusinessEventType = "inventory.low_stock"
	EventOutOfStock          BusinessEventType = "inventory.out_of_stock"
	
	// Delivery events
	EventDeliveryScheduled   BusinessEventType = "delivery.scheduled"
	EventDeliveryDispatched  BusinessEventType = "delivery.dispatched"
	EventDeliveryDelivered   BusinessEventType = "delivery.delivered"
	EventDeliveryFailed      BusinessEventType = "delivery.failed"
	EventDeliveryReturned    BusinessEventType = "delivery.returned"
	
	// Notification events
	EventNotificationSent    BusinessEventType = "notification.sent"
	EventNotificationFailed  BusinessEventType = "notification.failed"
	EventNotificationOpened  BusinessEventType = "notification.opened"
	EventNotificationClicked BusinessEventType = "notification.clicked"
	
	// Security events
	EventSecurityAlert        BusinessEventType = "security.alert"
	EventSuspiciousActivity   BusinessEventType = "security.suspicious_activity"
	EventBruteForceAttempt    BusinessEventType = "security.brute_force"
	EventAccountLocked        BusinessEventType = "security.account_locked"
	EventUnauthorizedAccess   BusinessEventType = "security.unauthorized_access"
	
	// System events
	EventSystemMaintenance    BusinessEventType = "system.maintenance"
	EventSystemDegraded       BusinessEventType = "system.degraded"
	EventSystemRecovered      BusinessEventType = "system.recovered"
	EventConfigChanged        BusinessEventType = "system.config_changed"
	EventFeatureFlagChanged   BusinessEventType = "system.feature_flag_changed"
)

// BusinessLogger provides high-level business event logging
type BusinessLogger struct {
	logger *Logger
}

// NewBusinessLogger creates a new business logger
func NewBusinessLogger(logger *Logger) *BusinessLogger {
	return &BusinessLogger{logger: logger}
}

// LogEvent logs a business event with standard fields
func (b *BusinessLogger) LogEvent(ctx context.Context, eventType BusinessEventType, entityType, entityID string, fields map[string]any) {
	// Enrich with standard business fields
	enrichedFields := map[string]any{
		"event_type":     string(eventType),
		"entity_type":    entityType,
		"entity_id":      entityID,
		"event_timestamp": time.Now().UTC().Format(time.RFC3339Nano),
	}
	
	// Merge custom fields
	for k, v := range fields {
		enrichedFields[k] = v
	}
	
	// Set component for business logging
	ctx = SetComponent(ctx, "biz")
	
	b.logger.InfoContext(ctx, fmt.Sprintf("business_event: %s", eventType), enrichedFields)
}

// OrderCreated logs an order creation event
func (b *BusinessLogger) OrderCreated(ctx context.Context, orderID, userID, tenantID string, amount float64, currency string, items int, metadata map[string]any) {
	fields := map[string]any{
		"order_id":     orderID,
		"user_id":      userID,
		"tenant_id":    tenantID,
		"amount":       amount,
		"currency":     currency,
		"item_count":   items,
		"funnel_stage": "purchase",
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventOrderCreated, "order", orderID, fields)
}

// OrderCompleted logs an order completion event
func (b *BusinessLogger) OrderCompleted(ctx context.Context, orderID, userID, tenantID string, metadata map[string]any) {
	fields := map[string]any{
		"order_id":     orderID,
		"user_id":      userID,
		"tenant_id":    tenantID,
		"funnel_stage": "completed",
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventOrderCompleted, "order", orderID, fields)
}

// OrderCancelled logs an order cancellation event
func (b *BusinessLogger) OrderCancelled(ctx context.Context, orderID, userID, tenantID, reason string, metadata map[string]any) {
	fields := map[string]any{
		"order_id":     orderID,
		"user_id":      userID,
		"tenant_id":    tenantID,
		"cancel_reason": reason,
		"funnel_stage": "cancelled",
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventOrderCancelled, "order", orderID, fields)
}

// PaymentInitiated logs a payment initiation event
func (b *BusinessLogger) PaymentInitiated(ctx context.Context, paymentID, orderID, userID, tenantID string, amount float64, currency, method string, metadata map[string]any) {
	fields := map[string]any{
		"payment_id":   paymentID,
		"order_id":     orderID,
		"user_id":      userID,
		"tenant_id":    tenantID,
		"amount":       amount,
		"currency":     currency,
		"payment_method": method,
		"funnel_stage": "payment_initiated",
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventPaymentInitiated, "payment", paymentID, fields)
}

// PaymentCompleted logs a payment completion event
func (b *BusinessLogger) PaymentCompleted(ctx context.Context, paymentID, orderID, userID, tenantID string, amount float64, currency, method, transactionID string, metadata map[string]any) {
	fields := map[string]any{
		"payment_id":     paymentID,
		"order_id":       orderID,
		"user_id":        userID,
		"tenant_id":      tenantID,
		"amount":         amount,
		"currency":       currency,
		"payment_method": method,
		"transaction_id": transactionID,
		"funnel_stage":   "payment_completed",
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventPaymentCompleted, "payment", paymentID, fields)
}

// PaymentFailed logs a payment failure event
func (b *BusinessLogger) PaymentFailed(ctx context.Context, paymentID, orderID, userID, tenantID string, amount float64, currency, method, errorCode, errorMessage string, metadata map[string]any) {
	fields := map[string]any{
		"payment_id":     paymentID,
		"order_id":       orderID,
		"user_id":        userID,
		"tenant_id":      tenantID,
		"amount":         amount,
		"currency":       currency,
		"payment_method": method,
		"error_code":     errorCode,
		"error_message":  errorMessage,
		"funnel_stage":   "payment_failed",
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventPaymentFailed, "payment", paymentID, fields)
}

// UserRegistered logs a user registration event
func (b *BusinessLogger) UserRegistered(ctx context.Context, userID, email, phone, tenantID, source string, metadata map[string]any) {
	fields := map[string]any{
		"user_id":  userID,
		"email":    email,
		"phone":    phone,
		"tenant_id": tenantID,
		"source":   source, // organic, referral, paid, etc.
		"funnel_stage": "registration",
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventUserRegistered, "user", userID, fields)
}

// UserLoggedIn logs a user login event
func (b *BusinessLogger) UserLoggedIn(ctx context.Context, userID, tenantID, method, ip, userAgent string, metadata map[string]any) {
	fields := map[string]any{
		"user_id":      userID,
		"tenant_id":    tenantID,
		"login_method": method, // password, oauth, mfa, sso
		"client_ip":    ip,
		"user_agent":   userAgent,
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventUserLoggedIn, "user", userID, fields)
}

// InventoryReserved logs an inventory reservation event
func (b *BusinessLogger) InventoryReserved(ctx context.Context, productID, orderID, tenantID string, quantity int, metadata map[string]any) {
	fields := map[string]any{
		"product_id":  productID,
		"order_id":    orderID,
		"tenant_id":   tenantID,
		"quantity":    quantity,
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventInventoryReserved, "inventory", productID, fields)
}

// LowStockAlert logs a low stock alert
func (b *BusinessLogger) LowStockAlert(ctx context.Context, productID, tenantID string, currentStock, threshold int, metadata map[string]any) {
	fields := map[string]any{
		"product_id":     productID,
		"tenant_id":      tenantID,
		"current_stock":  currentStock,
		"threshold":      threshold,
		"severity":       "warning",
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventLowStockAlert, "inventory", productID, fields)
}

// DeliveryDispatched logs a delivery dispatch event
func (b *BusinessLogger) DeliveryDispatched(ctx context.Context, deliveryID, orderID, tenantID, courierID string, metadata map[string]any) {
	fields := map[string]any{
		"delivery_id":  deliveryID,
		"order_id":     orderID,
		"tenant_id":    tenantID,
		"courier_id":   courierID,
		"status":       "dispatched",
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventDeliveryDispatched, "delivery", deliveryID, fields)
}

// DeliveryDelivered logs a delivery completion event
func (b *BusinessLogger) DeliveryDelivered(ctx context.Context, deliveryID, orderID, tenantID string, metadata map[string]any) {
	fields := map[string]any{
		"delivery_id": deliveryID,
		"order_id":    orderID,
		"tenant_id":   tenantID,
		"status":      "delivered",
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventDeliveryDelivered, "delivery", deliveryID, fields)
}

// SecurityAlert logs a security alert
func (b *BusinessLogger) SecurityAlert(ctx context.Context, alertType, severity, userID, tenantID, ip, description string, metadata map[string]any) {
	fields := map[string]any{
		"alert_type":  alertType,
		"severity":    severity,
		"user_id":     userID,
		"tenant_id":   tenantID,
		"client_ip":   ip,
		"description": description,
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventSecurityAlert, "security", "alert_"+alertType, fields)
}

// NotificationSent logs a notification sent event
func (b *BusinessLogger) NotificationSent(ctx context.Context, notificationID, userID, tenantID, channel, template string, metadata map[string]any) {
	fields := map[string]any{
		"notification_id": notificationID,
		"user_id":         userID,
		"tenant_id":       tenantID,
		"channel":         channel, // email, push, sms, in_app
		"template":        template,
		"status":          "sent",
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventNotificationSent, "notification", notificationID, fields)
}

// SystemDegraded logs a system degradation event
func (b *BusinessLogger) SystemDegraded(ctx context.Context, component, severity, description string, metadata map[string]any) {
	fields := map[string]any{
		"component":   component,
		"severity":    severity,
		"description": description,
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventSystemDegraded, "system", component, fields)
}

// SystemRecovered logs a system recovery event
func (b *BusinessLogger) SystemRecovered(ctx context.Context, component string, metadata map[string]any) {
	fields := map[string]any{
		"component": component,
		"status":    "recovered",
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventSystemRecovered, "system", component, fields)
}

// FeatureFlagChanged logs a feature flag change
func (b *BusinessLogger) FeatureFlagChanged(ctx context.Context, flagName string, enabled bool, changedBy, tenantID string, metadata map[string]any) {
	fields := map[string]any{
		"flag_name":  flagName,
		"enabled":    enabled,
		"changed_by": changedBy,
		"tenant_id":  tenantID,
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	b.LogEvent(ctx, EventFeatureFlagChanged, "feature_flag", flagName, fields)
}