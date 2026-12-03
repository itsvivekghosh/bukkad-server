package controller

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// ParseUintParam parses a uint64 parameter from the URL.
func ParseUintParam(c *fiber.Ctx, param string) (uint64, error) {
	idStr := c.Params(param)
	if idStr == "" {
		return 0, fiber.ErrBadRequest
	}
	return strconv.ParseUint(idStr, 10, 64)
}

// ParseIntParam parses an int64 parameter from the URL.
func ParseIntParam(c *fiber.Ctx, param string) (int64, error) {
	idStr := c.Params(param)
	if idStr == "" {
		return 0, fiber.ErrBadRequest
	}
	return strconv.ParseInt(idStr, 10, 64)
}