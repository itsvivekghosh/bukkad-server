package error

import (
	"testing"
)

func TestApiError(t *testing.T) {
	err := NewApiError(400, "BAD_REQUEST", "invalid input", "trace-123")
	if err.Status != 400 {
		t.Fatalf("expected status 400, got %d", err.Status)
	}
	if err.Code != "BAD_REQUEST" {
		t.Fatalf("expected code BAD_REQUEST, got %s", err.Code)
	}
	if err.Message != "invalid input" {
		t.Fatalf("expected message invalid input, got %s", err.Message)
	}
	if err.TraceID != "trace-123" {
		t.Fatalf("expected trace_id trace-123, got %s", err.TraceID)
	}
	if err.Timestamp.IsZero() {
		t.Fatal("expected non-zero timestamp")
	}
	if err.Error() == "" {
		t.Fatal("expected non-empty error string")
	}
}

func TestBusinessException(t *testing.T) {
	err := NewBusinessException("invalid business rule")
	if err.Status != 400 {
		t.Fatalf("expected status 400, got %d", err.Status)
	}
	if err.Code != "BUSINESS_ERROR" {
		t.Fatalf("expected code BUSINESS_ERROR, got %s", err.Code)
	}
}

func TestResourceNotFoundException(t *testing.T) {
	err := NewResourceNotFoundException("user")
	if err.Status != 404 {
		t.Fatalf("expected status 404, got %d", err.Status)
	}
	if err.Code != "RESOURCE_NOT_FOUND" {
		t.Fatalf("expected code RESOURCE_NOT_FOUND, got %s", err.Code)
	}
}

func TestUnauthorizedException(t *testing.T) {
	err := NewUnauthorizedException("invalid token")
	if err.Status != 401 {
		t.Fatalf("expected status 401, got %d", err.Status)
	}
	if err.Code != "UNAUTHORIZED" {
		t.Fatalf("expected code UNAUTHORIZED, got %s", err.Code)
	}
}

func TestDuplicateRequestException(t *testing.T) {
	err := NewDuplicateRequestException("duplicate key")
	if err.Status != 409 {
		t.Fatalf("expected status 409, got %d", err.Status)
	}
	if err.Code != "DUPLICATE_REQUEST" {
		t.Fatalf("expected code DUPLICATE_REQUEST, got %s", err.Code)
	}
}

func TestFraudBlockedException(t *testing.T) {
	err := NewFraudBlockedException("high risk")
	if err.Status != 403 {
		t.Fatalf("expected status 403, got %d", err.Status)
	}
	if err.Code != "FRAUD_BLOCKED" {
		t.Fatalf("expected code FRAUD_BLOCKED, got %s", err.Code)
	}
}

func TestPageSizeExceededException(t *testing.T) {
	err := NewPageSizeExceededException("page too large")
	if err.Status != 400 {
		t.Fatalf("expected status 400, got %d", err.Status)
	}
	if err.Code != "PAGE_SIZE_EXCEEDED" {
		t.Fatalf("expected code PAGE_SIZE_EXCEEDED, got %s", err.Code)
	}
}

func TestPaymentGatewayException(t *testing.T) {
	err := NewPaymentGatewayException("gateway timeout")
	if err.Status != 502 {
		t.Fatalf("expected status 502, got %d", err.Status)
	}
	if err.Code != "PAYMENT_GATEWAY_ERROR" {
		t.Fatalf("expected code PAYMENT_GATEWAY_ERROR, got %s", err.Code)
	}
}

func TestUpstreamUnavailableException(t *testing.T) {
	err := NewUpstreamUnavailableException("payment-service")
	if err.Status != 502 {
		t.Fatalf("expected status 502, got %d", err.Status)
	}
	if err.Code != "UPSTREAM_UNAVAILABLE" {
		t.Fatalf("expected code UPSTREAM_UNAVAILABLE, got %s", err.Code)
	}
}

func TestSseCapacityExceededException(t *testing.T) {
	err := NewSseCapacityExceededException("too many connections")
	if err.Status != 503 {
		t.Fatalf("expected status 503, got %d", err.Status)
	}
	if err.Code != "SSE_CAPACITY_EXCEEDED" {
		t.Fatalf("expected code SSE_CAPACITY_EXCEEDED, got %s", err.Code)
	}
}
