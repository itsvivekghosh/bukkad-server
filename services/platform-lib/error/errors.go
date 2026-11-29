package error

import (
	"fmt"
	"time"
)

// ApiError represents a structured API error body shared across services.
type ApiError struct {
	Status    int       `json:"status"`
	Code      string    `json:"code"`
	Message   string    `json:"message"`
	TraceID   string    `json:"trace_id,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// NewApiError creates a new ApiError with the current timestamp.
func NewApiError(status int, code, message, traceID string) *ApiError {
	return &ApiError{
		Status:    status,
		Code:      code,
		Message:   message,
		TraceID:   traceID,
		Timestamp: time.Now(),
	}
}

// Error implements the error interface.
func (e *ApiError) Error() string {
	return fmt.Sprintf("%d %s: %s", e.Status, e.Code, e.Message)
}

// BusinessException represents a business rule violation (HTTP 400).
type BusinessException struct {
	*ApiError
}

func NewBusinessException(message string) *BusinessException {
	return &BusinessException{ApiError: NewApiError(400, "BUSINESS_ERROR", message, "")}
}

// ResourceNotFoundException represents a missing resource (HTTP 404).
type ResourceNotFoundException struct {
	*ApiError
}

func NewResourceNotFoundException(resource string) *ResourceNotFoundException {
	return &ResourceNotFoundException{ApiError: NewApiError(404, "RESOURCE_NOT_FOUND", resource+" not found", "")}
}

// UnauthorizedException represents an authentication failure (HTTP 401).
type UnauthorizedException struct {
	*ApiError
}

func NewUnauthorizedException(message string) *UnauthorizedException {
	return &UnauthorizedException{ApiError: NewApiError(401, "UNAUTHORIZED", message, "")}
}

// DuplicateRequestException represents an idempotency violation (HTTP 409).
type DuplicateRequestException struct {
	*ApiError
}

func NewDuplicateRequestException(message string) *DuplicateRequestException {
	return &DuplicateRequestException{ApiError: NewApiError(409, "DUPLICATE_REQUEST", message, "")}
}

// FraudBlockedException represents a fraud-blocked operation (HTTP 403).
type FraudBlockedException struct {
	*ApiError
}

func NewFraudBlockedException(message string) *FraudBlockedException {
	return &FraudBlockedException{ApiError: NewApiError(403, "FRAUD_BLOCKED", message, "")}
}

// PageSizeExceededException represents an oversized page request (HTTP 400).
type PageSizeExceededException struct {
	*ApiError
}

func NewPageSizeExceededException(message string) *PageSizeExceededException {
	return &PageSizeExceededException{ApiError: NewApiError(400, "PAGE_SIZE_EXCEEDED", message, "")}
}

// PaymentGatewayException represents a payment gateway failure (HTTP 502).
type PaymentGatewayException struct {
	*ApiError
}

func NewPaymentGatewayException(message string) *PaymentGatewayException {
	return &PaymentGatewayException{ApiError: NewApiError(502, "PAYMENT_GATEWAY_ERROR", message, "")}
}

// UpstreamUnavailableException represents a downstream service failure (HTTP 502).
type UpstreamUnavailableException struct {
	*ApiError
}

func NewUpstreamUnavailableException(service string) *UpstreamUnavailableException {
	return &UpstreamUnavailableException{ApiError: NewApiError(502, "UPSTREAM_UNAVAILABLE", service+" unavailable", "")}
}

// SseCapacityExceededException represents SSE connection limit exceeded (HTTP 503).
type SseCapacityExceededException struct {
	*ApiError
}

func NewSseCapacityExceededException(message string) *SseCapacityExceededException {
	return &SseCapacityExceededException{ApiError: NewApiError(503, "SSE_CAPACITY_EXCEEDED", message, "")}
}
