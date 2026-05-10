package middleware

import (
	"errors"
	"strings"

	"backend/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type AppError struct {
	StatusCode int
	Code       string
	Message    string
	Details    any
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(status int, code, message string, details any) *AppError {
	return &AppError{
		StatusCode: status,
		Code:       code,
		Message:    message,
		Details:    details,
	}
}

func ErrorHandler(c *fiber.Ctx, err error) error {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return utils.Error(c, appErr.StatusCode, appErr.Code, appErr.Message, appErr.Details)
	}

	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		details := map[string]string{}
		for _, fieldErr := range validationErrs {
			details[strings.ToLower(fieldErr.Field())] = fieldErr.Tag()
		}

		return utils.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "validation failed", details)
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return utils.Error(c, fiber.StatusNotFound, "NOT_FOUND", "resource not found", nil)
	}

	return utils.Error(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", err.Error(), nil)
}
