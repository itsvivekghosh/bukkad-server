package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPNsPushSender_Send(t *testing.T) {
	var received bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = true
		if r.Header.Get("apns-topic") == "" {
			t.Error("expected apns-topic header")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	sender := NewAPNsPushSender(srv.URL, "key", "com.bhukkad.app")
	err := sender.Send(context.Background(), "device-token", NotificationPayload{Title: "Hi", Body: "There"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !received {
		t.Fatal("expected request to be received")
	}
}

func TestAPNsPushSender_NoEndpoint(t *testing.T) {
	sender := NewAPNsPushSender("", "", "")
	if err := sender.Send(context.Background(), "token", NotificationPayload{}); err != nil {
		t.Fatalf("no endpoint should be no-op, got %v", err)
	}
}

func TestAPNsPushSender_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	sender := NewAPNsPushSender(srv.URL, "", "")
	if err := sender.Send(context.Background(), "token", NotificationPayload{}); err == nil {
		t.Fatal("expected error for 400 status")
	}
}