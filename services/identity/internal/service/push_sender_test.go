package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPPushSender_Send(t *testing.T) {
	var received bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = true
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	sender := NewHTTPPushSender(srv.URL, "key")
	err := sender.Send(context.Background(), "token", NotificationPayload{Title: "Hi", Body: "There"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !received {
		t.Fatal("expected request to be received")
	}
}

func TestHTTPPushSender_NoEndpoint(t *testing.T) {
	sender := NewHTTPPushSender("", "")
	if err := sender.Send(context.Background(), "token", NotificationPayload{}); err != nil {
		t.Fatalf("no endpoint should be no-op, got %v", err)
	}
}

func TestHTTPPushSender_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	sender := NewHTTPPushSender(srv.URL, "")
	if err := sender.Send(context.Background(), "token", NotificationPayload{}); err == nil {
		t.Fatal("expected error for 500 status")
	}
}