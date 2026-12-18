package middleware

import (
	"errors"
	"log/slog"

	perrors "github.com/bhukkad/platform/errors"
	"github.com/gofiber/fiber/v2"
)

// RespondError writes a structured error response for handler-side use:
// it logs the raw error server-side (never leaking it for 5xx), keeps the
// handler-chosen status (AppError status overrides when set), and returns
// {error, code, message, retryable, request_id}. For status < 500 the
// service message is preserved in "error"/"message" for client compatibility.
func RespondError(c *fiber.Ctx, status int, err error) error {
	slog.Error("request failed",
		slog.String("path", c.Path()),
		slog.String("method", c.Method()),
		slog.String("request_id", fiberString(c.Locals("request_id"))),
		slog.Any("error", err),
	)
	code := "REQUEST_FAILED"
	msg := err.Error()
	var appErr *perrors.AppError
	if errors.As(err, &appErr) {
		code = appErr.Code
		msg = appErr.Message
		if appErr.Status != 0 {
			status = appErr.Status
		}
	}
	if status >= 500 {
		code = "INTERNAL_ERROR"
		msg = "internal server error"
	}
	return c.Status(status).JSON(fiber.Map{
		"error":      msg,
		"code":       code,
		"message":    msg,
		"retryable":  perrors.Retryable(err),
		"request_id": c.Locals("request_id"),
	})
}

func fiberString(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// ErrorMiddleware converts errors returned by handlers (Fiber's c.Next()
// error propagation) into standardized JSON responses:
// {error, message, retryable, request_id}. Internal error details are
// logged server-side and never leaked to clients.
func ErrorMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		if err == nil {
			return nil
		}
		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			return c.Status(fiberErr.Code).JSON(fiber.Map{
				"error":      fiberErr.Message,
				"message":    fiberErr.Message,
				"retryable":  fiberErr.Code >= 500,
				"request_id": c.Locals("request_id"),
			})
		}
		var appErr *perrors.AppError
		if errors.As(err, &appErr) {
			return c.Status(perrors.HTTPStatus(err)).JSON(fiber.Map{
				"error":      appErr.Code,
				"message":    appErr.Message,
				"retryable":  perrors.Retryable(err),
				"request_id": c.Locals("request_id"),
			})
		}
		slog.Error("unhandled error", slog.String("path", c.Path()), slog.String("method", c.Method()), slog.Any("error", err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":      "INTERNAL_ERROR",
			"message":    "An unexpected error occurred",
			"retryable":  false,
			"request_id": c.Locals("request_id"),
		})
	}
}
