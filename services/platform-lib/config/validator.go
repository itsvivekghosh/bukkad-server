package config

import (
	"fmt"
	"os"
	"strings"
)

// ServiceConfig holds validated configuration for a service.
type ServiceConfig struct {
	Service   string
	Database  string
	JWTKey    string
	Outbox    bool
	External  map[string]string
}

// Validator validates required environment variables for a service.
type Validator struct {
	service string
	required []string
	optional []string
}

// NewValidator creates a Validator for a service.
func NewValidator(service string, required, optional []string) *Validator {
	return &Validator{service: service, required: required, optional: optional}
}

// Validate checks that all required env vars are set. Returns an error listing missing.
func (v *Validator) Validate() error {
	var missing []string
	for _, key := range v.required {
		if strings.TrimSpace(os.Getenv(key)) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("service %s missing required env vars: %s", v.service, strings.Join(missing, ", "))
	}
	return nil
}

// Load builds a ServiceConfig from env.
func (v *Validator) Load() *ServiceConfig {
	external := make(map[string]string)
	for _, key := range v.optional {
		if val := os.Getenv(key); val != "" {
			external[key] = val
		}
	}
	return &ServiceConfig{
		Service:  v.service,
		Database: os.Getenv("DATABASE_URL"),
		JWTKey:   os.Getenv("JWT_PRIVATE_KEY"),
		Outbox:   os.Getenv("OUTBOX_ENABLED") == "true",
		External: external,
	}
}

// Service validators for each service.
var (
	IdentityValidator = NewValidator("identity",
		[]string{"DATABASE_URL"},
		[]string{"JWT_PRIVATE_KEY", "JWT_PUBLIC_KEY", "PUSH_FCM_ENDPOINT", "PUSH_APNS_ENDPOINT", "PUSH_API_KEY"})
	CatalogValidator = NewValidator("catalog",
		[]string{"DATABASE_URL"},
		[]string{"ELASTICSEARCH_URL"})
	CommerceValidator = NewValidator("commerce",
		[]string{"DATABASE_URL"},
		[]string{"KAFKA_BROKERS", "REDIS_URL"})
	EngagementValidator = NewValidator("engagement",
		[]string{"DATABASE_URL"},
		[]string{"EMBEDDING_MODEL", "REDIS_URL"})
	AdminValidator = NewValidator("admin",
		[]string{"DATABASE_URL"},
		[]string{"AWS_REGION", "KAFKA_BROKERS"})
	GatewayValidator = NewValidator("gateway",
		[]string{},
		[]string{"GATEWAY_ROUTES", "REDIS_URL"})
)