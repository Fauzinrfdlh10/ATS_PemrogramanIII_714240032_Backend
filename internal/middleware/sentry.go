package middleware

import (
	"github.com/getsentry/sentry-go"
	"github.com/gofiber/fiber/v2"
)

func CaptureErrors() fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		if err != nil {
			sentry.CaptureException(err)
		}
		return err
	}
}
