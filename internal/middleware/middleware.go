package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/user/go-user-api/internal/logger"
	"go.uber.org/zap"

	"github.com/google/uuid"
)

const requestIDHeader = "X-Request-Id"

// RequestID injects a unique request ID into every response header.
// If the caller already supplied an X-Request-Id header, that value is reused.
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		rid := c.Get(requestIDHeader)
		if rid == "" {
			rid = uuid.New().String()
		}
		c.Set(requestIDHeader, rid)
		c.Locals("requestId", rid)
		return c.Next()
	}
}

// Logger logs method, path, status code and duration for every request.
func Logger() fiber.Handler {
	log := logger.Get()
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start)

		rid, _ := c.Locals("requestId").(string)
		log.Info("request",
			zap.String("requestId", rid),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", c.Response().StatusCode()),
			zap.Duration("duration", duration),
		)
		return err
	}
}
