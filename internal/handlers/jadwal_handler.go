package handlers

import (
	"strconv"

	"backend/internal/dto"
	"backend/internal/services"
	"backend/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type JadwalHandler struct {
	service   *services.JadwalService
	validator *validator.Validate
}

func NewJadwalHandler(service *services.JadwalService) *JadwalHandler {
	return &JadwalHandler{service: service, validator: validator.New()}
}

func (h *JadwalHandler) FindAll(c *fiber.Ctx) error {
	base := parsePagination(c)
	filmID, _ := strconv.ParseUint(c.Query("film_id", "0"), 10, 64)
	studioID, _ := strconv.ParseUint(c.Query("studio_id", "0"), 10, 64)

	query := dto.JadwalQuery{
		PaginationQuery: base,
		FilmID:          uint(filmID),
		StudioID:        uint(studioID),
		Date:            c.Query("date"),
		DateFrom:        c.Query("date_from"),
		DateTo:          c.Query("date_to"),
	}

	jadwals, total, err := h.service.FindAll(query)
	if err != nil {
		return err
	}

	return utils.SuccessWithMeta(c, fiber.StatusOK, jadwals, dto.ListMeta{Total: total, Page: query.Page, Limit: query.Limit})
}

func (h *JadwalHandler) FindByID(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	jadwal, err := h.service.FindByID(id)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, jadwal)
}

func (h *JadwalHandler) Create(c *fiber.Ctx) error {
	var payload dto.JadwalRequest
	if err := c.BodyParser(&payload); err != nil {
		return err
	}
	if err := h.validator.Struct(payload); err != nil {
		return err
	}

	actorID := getActorID(c)
	jadwal, err := h.service.Create(actorID, payload)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusCreated, jadwal)
}

func (h *JadwalHandler) Update(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	var payload dto.JadwalRequest
	if err := c.BodyParser(&payload); err != nil {
		return err
	}
	if err := h.validator.Struct(payload); err != nil {
		return err
	}

	actorID := getActorID(c)
	jadwal, err := h.service.Update(actorID, id, payload)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, jadwal)
}

func (h *JadwalHandler) Delete(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	force := c.Query("force") == "true"
	actorID := getActorID(c)
	if err := h.service.Delete(actorID, id, force); err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, fiber.Map{"message": "jadwal deleted"})
}

func (h *JadwalHandler) Restore(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	actorID := getActorID(c)
	jadwal, err := h.service.Restore(actorID, id)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, jadwal)
}
