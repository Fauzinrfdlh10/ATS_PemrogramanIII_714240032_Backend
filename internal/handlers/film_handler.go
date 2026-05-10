package handlers

import (
	"backend/internal/dto"
	"backend/internal/middleware"
	"backend/internal/services"
	"backend/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type FilmHandler struct {
	service   *services.FilmService
	validator *validator.Validate
}

func NewFilmHandler(service *services.FilmService) *FilmHandler {
	return &FilmHandler{service: service, validator: validator.New()}
}

func (h *FilmHandler) FindAll(c *fiber.Ctx) error {
	query := parsePagination(c)
	films, total, err := h.service.FindAll(query)
	if err != nil {
		return err
	}

	return utils.SuccessWithMeta(c, fiber.StatusOK, films, dto.ListMeta{Total: total, Page: query.Page, Limit: query.Limit})
}

func (h *FilmHandler) FindByID(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	film, err := h.service.FindByID(id)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, film)
}

func (h *FilmHandler) Create(c *fiber.Ctx) error {
	var payload dto.FilmRequest
	if err := c.BodyParser(&payload); err != nil {
		return err
	}
	if err := h.validator.Struct(payload); err != nil {
		return err
	}

	actorID := getActorID(c)
	film, err := h.service.Create(actorID, payload)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusCreated, film)
}

func (h *FilmHandler) Update(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	var payload dto.FilmRequest
	if err := c.BodyParser(&payload); err != nil {
		return err
	}
	if err := h.validator.Struct(payload); err != nil {
		return err
	}

	actorID := getActorID(c)
	film, err := h.service.Update(actorID, id, payload)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, film)
}

func (h *FilmHandler) Delete(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	force := c.Query("force") == "true"
	actorID := getActorID(c)
	if err := h.service.Delete(actorID, id, force); err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, fiber.Map{"message": "film deleted"})
}

func (h *FilmHandler) Restore(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	actorID := getActorID(c)
	film, err := h.service.Restore(actorID, id)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, film)
}

func getActorID(c *fiber.Ctx) *uint {
	user := middleware.CurrentUser(c)
	if user == nil {
		return nil
	}
	return &user.ID
}
