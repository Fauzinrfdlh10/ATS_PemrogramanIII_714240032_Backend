package utils

import "github.com/gofiber/fiber/v2"

func Success(c *fiber.Ctx, status int, data any) error {
	return c.Status(status).JSON(fiber.Map{
		"data": data,
	})
}

func SuccessWithMeta(c *fiber.Ctx, status int, data any, meta any) error {
	return c.Status(status).JSON(fiber.Map{
		"data": data,
		"meta": meta,
	})
}

func Error(c *fiber.Ctx, status int, code, message string, details any) error {
	return c.Status(status).JSON(fiber.Map{
		"error": fiber.Map{
			"code":    code,
			"message": message,
			"details": details,
		},
	})
}
