package handlers

import (
	"backend/internal/dto"
	"backend/internal/services"
	"backend/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type StudioHandler struct {
	service   *services.StudioService
	validator *validator.Validate
}

func NewStudioHandler(service *services.StudioService) *StudioHandler {
	return &StudioHandler{service: service, validator: validator.New()}
}

func (h *StudioHandler) FindAll(c *fiber.Ctx) error {
	query := parsePagination(c)
	studios, total, err := h.service.FindAll(query)
	if err != nil {
		return err
	}

	return utils.SuccessWithMeta(c, fiber.StatusOK, studios, dto.ListMeta{Total: total, Page: query.Page, Limit: query.Limit})
}

func (h *StudioHandler) FindByID(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	studio, err := h.service.FindByID(id)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, studio)
}

func (h *StudioHandler) Create(c *fiber.Ctx) error {
	var payload dto.StudioRequest
	if err := c.BodyParser(&payload); err != nil {
		return err
	}
	if err := h.validator.Struct(payload); err != nil {
		return err
	}

	actorID := getActorID(c)
	studio, err := h.service.Create(actorID, payload)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusCreated, studio)
}

func (h *StudioHandler) Update(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	var payload dto.StudioRequest
	if err := c.BodyParser(&payload); err != nil {
		return err
	}
	if err := h.validator.Struct(payload); err != nil {
		return err
	}

	actorID := getActorID(c)
	studio, err := h.service.Update(actorID, id, payload)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, studio)
}

func (h *StudioHandler) Delete(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	force := c.Query("force") == "true"
	actorID := getActorID(c)
	if err := h.service.Delete(actorID, id, force); err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, fiber.Map{"message": "studio deleted"})
}

func (h *StudioHandler) Restore(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	actorID := getActorID(c)
	studio, err := h.service.Restore(actorID, id)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, studio)
}
