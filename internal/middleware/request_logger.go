package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func RequestLogger(logger *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start)

		fields := []zap.Field{
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", c.Response().StatusCode()),
			zap.Duration("duration", duration),
			zap.String("request_id", requestID(c)),
		}

		if err != nil {
			fields = append(fields, zap.Error(err))
			logger.Error("request completed with error", fields...)
			return err
		}
		if c.Response().StatusCode() >= 400 {
			logger.Warn("request completed", fields...)
			return nil
		}
		logger.Info("request completed", fields...)
		return nil
	}
}

func requestID(c *fiber.Ctx) string {
	value, ok := c.Locals("request_id").(string)
	if !ok {
		return ""
	}
	return value
}
