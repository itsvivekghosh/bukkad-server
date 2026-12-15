package middleware

import (
	"fmt"

	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/logger"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/gofiber/fiber/v2"
)

// ErrorHandlerMiddleware centralizes error handling.
type ErrorHandlerMiddleware struct {
	log *logger.Logger
}

// NewErrorHandlerMiddleware creates a new ErrorHandlerMiddleware.
func NewErrorHandlerMiddleware(log *logger.Logger) *ErrorHandlerMiddleware {
	return &ErrorHandlerMiddleware{log: log}
}

// Handler returns the fiber error handler.
func (m *ErrorHandlerMiddleware) Handler() fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		ctx := c.UserContext()
		traceID := GetTraceID(c)
		requestID := GetRequestID(c)
		appErr := exception.NormalizeError(err).WithContext(traceID, requestID, c.Route().Path)
		m.log.ErrorContext(ctx, "handled_error",
			"trace_id", traceID, "request_id", requestID,
			"error_code", appErr.Code, "message", appErr.Message,
			"status_code", appErr.HTTPStatus(), "source_file", appErr.File,
			"source_line", appErr.Line, "operation", appErr.Operation)
		return response.Error(c, appErr)
	}
}

// RecoverMiddleware recovers from panics.
type RecoverMiddleware struct {
	log *logger.Logger
}

// NewRecoverMiddleware creates a new RecoverMiddleware.
func NewRecoverMiddleware(log *logger.Logger) *RecoverMiddleware {
	return &RecoverMiddleware{log: log}
}

// Handler returns the fiber handler.
func (m *RecoverMiddleware) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				ctx := c.UserContext()
				traceID := GetTraceID(c)
				requestID := GetRequestID(c)
				m.log.ErrorContext(ctx, "panic_recovered",
					"trace_id", traceID, "request_id", requestID,
					"panic", fmt.Sprintf("%v", r), "route", c.Route().Path)
				appErr := exception.Internal("internal server error", nil).
					WithContext(traceID, requestID, c.Route().Path)
				_ = response.Error(c, appErr)
			}
		}()
		return c.Next()
	}
}