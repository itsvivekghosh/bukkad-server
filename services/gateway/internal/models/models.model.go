package models

import (
	"time"

	"github.com/google/uuid"
)

type Service struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	URL         string    `json:"url" db:"url"`
	HealthPath  string    `json:"health_path" db:"health_path"`
	Metadata    map[string]string `json:"metadata" db:"metadata"`
	Status      string    `json:"status" db:"status"`
	RegisteredAt time.Time  `json:"registered_at" db:"registered_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

type Route struct {
	ID        uuid.UUID `json:"id" db:"id"`
	ServiceID uuid.UUID `json:"service_id" db:"service_id"`
	Path      string    `json:"path" db:"path"`
	Method    string    `json:"method" db:"method"`
	TargetURL string    `json:"target_url" db:"target_url"`
	Timeout   int       `json:"timeout" db:"timeout"`
	Retries   int       `json:"retries" db:"retries"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
}

type ServiceInfo struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	URL         string            `json:"url"`
	HealthPath  string            `json:"health_path"`
	Metadata    map[string]string `json:"metadata"`
	Status      string            `json:"status"`
	RegisteredAt string           `json:"registered_at"`
	UpdatedAt   string            `json:"updated_at"`
}

type RouteRequest struct {
	ServiceName string `json:"service_name" validate:"required"`
	Path        string `json:"path" validate:"required"`
	Method      string `json:"method" validate:"required"`
	TargetURL   string `json:"target_url" validate:"required,url"`
	Timeout     int    `json:"timeout"`
	Retries     int    `json:"retries"`
}

type RouteInfo struct {
	ID        string `json:"id"`
	ServiceID string `json:"service_id"`
	Path      string `json:"path"`
	Method    string `json:"method"`
	TargetURL string `json:"target_url"`
	Timeout   int    `json:"timeout"`
	Retries   int    `json:"retries"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type HealthInfo struct {
	ServiceName string    `json:"service_name"`
	Status      string    `json:"status"`
	LastCheck   time.Time `json:"last_check"`
}

type DLQEntry struct {
	ID          string    `json:"id"`
	Topic       string    `json:"topic"`
	Partition   int       `json:"partition"`
	Offset      int64     `json:"offset"`
	Key         string    `json:"key"`
	Value       string    `json:"value"`
	Error       string    `json:"error"`
	RetryCount  int       `json:"retry_count"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type DLQFilter struct {
	Topic     string `form:"topic"`
	Status    string `form:"status"`
	Limit     int    `form:"limit"`
	Offset    int    `form:"offset"`
}

type DLQReprocessRequest struct {
	ID string `json:"id" validate:"required"`
}

type BatchReprocessRequest struct {
	IDs []string `json:"ids" validate:"required,min=1"`
}

type DLQSkipRequest struct {
	ID string `json:"id" validate:"required"`
}