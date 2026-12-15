package middleware

import (
	"context"
	"fmt"
	"time"
	"github.com/gofiber/fiber/v2"
	"github.com/bhukkad/catalog/pkg/exception"
	"github.com/bhukkad/catalog/pkg/logger"
	"github.com/bhukkad/catalog/pkg/response"
)

type ErrorHandlerMiddleware struct{ log *logger.Logger }
func NewErrorHandlerMiddleware(log *logger.Logger) *ErrorHandlerMiddleware { return &ErrorHandlerMiddleware{log: log} }
func (m *ErrorHandlerMiddleware) Handler() fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		ctx := c.UserContext(); traceID := logger.GetTraceID(ctx); requestID := logger.GetRequestID(ctx)
		appErr := exception.NormalizeError(err); appErr = appErr.WithContext(traceID, requestID, c.Route().Path)
		m.log.ErrorContext(ctx, "handled_error", "trace_id", traceID, "request_id", requestID, "error_code", appErr.Code, "message", appErr.Message, "status_code", appErr.HTTPStatus(), "source_file", appErr.File, "source_line", appErr.Line, "operation", appErr.Operation, "cause", appErr.Cause)
		errorResp := response.Error(requestID, string(appErr.Code), appErr.Message)
		return c.Status(appErr.HTTPStatus()).JSON(errorResp)
	}
}

type RecoverMiddleware struct{ log *logger.Logger }
func NewRecoverMiddleware(log *logger.Logger) *RecoverMiddleware { return &RecoverMiddleware{log: log} }
func (m *RecoverMiddleware) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				ctx := c.UserContext(); traceID := logger.GetTraceID(ctx); requestID := logger.GetRequestID(ctx)
				m.log.ErrorContext(ctx, "panic_recovered", "trace_id", traceID, "request_id", requestID, "panic", fmt.Sprintf("%v", r), "route", c.Route().Path)
				appErr := exception.Internal("internal server error", nil); appErr = appErr.WithContext(traceID, requestID, c.Route().Path)
				errorResp := response.Error(requestID, string(appErr.Code), appErr.Message)
				_ = c.Status(appErr.HTTPStatus()).JSON(errorResp)
			}
		}()
		return c.Next()
	}
}

type TimeoutMiddleware struct{ timeoutMs int }
func NewTimeoutMiddleware(timeoutMs int) *TimeoutMiddleware { return &TimeoutMiddleware{timeoutMs: timeoutMs} }
func (m *TimeoutMiddleware) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.UserContext(); deadline := time.Now().Add(time.Duration(m.timeoutMs) * time.Millisecond)
		ctx = withDeadline(ctx, deadline); c.SetUserContext(ctx); return c.Next()
	}
}

func withDeadline(ctx context.Context, deadline time.Time) context.Context { return context.WithValue(ctx, deadlineKey{}, deadline) }
type deadlineKey struct{}
func DeadlineFromContext(ctx context.Context) (time.Time, bool) { d, ok := ctx.Value(deadlineKey{}).(time.Time); return d, ok }
