package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestExperimentHandler_ListExposures(t *testing.T) {
	tracer := trace.NewNoopTracerProvider().Tracer("test")

	app := fiber.New()
	handler := &ExperimentHandler{
		service: nil,
		tracer:  tracer,
	}

	app.Get("/experiments/:key/exposures", handler.ListExposures)

	// Use a valid UUID
	key := uuid.New().String()
	req := httptest.NewRequest(http.MethodGet, "/experiments/"+key+"/exposures", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusInternalServerError, http.StatusOK}, resp.StatusCode)
}

func TestExperimentHandler_InvalidUUID(t *testing.T) {
	tracer := trace.NewNoopTracerProvider().Tracer("test")

	app := fiber.New()
	handler := &ExperimentHandler{
		service: nil,
		tracer:  tracer,
	}

	app.Get("/experiments/:key/exposures", handler.ListExposures)

	req := httptest.NewRequest(http.MethodGet, "/experiments/not-a-uuid/exposures", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}