package handlers

import (
	"backend/internal/dto"
	"backend/internal/services"
	"backend/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	service   *services.AuthService
	validator *validator.Validate
}

func NewAuthHandler(service *services.AuthService) *AuthHandler {
	return &AuthHandler{service: service, validator: validator.New()}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var payload dto.LoginRequest
	if err := c.BodyParser(&payload); err != nil {
		return err
	}
	if err := h.validator.Struct(payload); err != nil {
		return err
	}

	result, err := h.service.Login(payload)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, result)
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var payload dto.RefreshRequest
	if err := c.BodyParser(&payload); err != nil {
		return err
	}
	if err := h.validator.Struct(payload); err != nil {
		return err
	}

	result, err := h.service.Refresh(payload)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, result)
}
