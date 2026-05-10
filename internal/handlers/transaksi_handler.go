package handlers

import (
	"backend/internal/dto"
	"backend/internal/services"
	"backend/internal/utils"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type TransaksiHandler struct {
	service   *services.TransaksiService
	validator *validator.Validate
}

func NewTransaksiHandler(service *services.TransaksiService) *TransaksiHandler {
	return &TransaksiHandler{service: service, validator: validator.New()}
}

func (h *TransaksiHandler) FindAll(c *fiber.Ctx) error {
	base := parsePagination(c)
	jadwalID, _ := strconv.ParseUint(c.Query("jadwal_id", "0"), 10, 64)
	query := dto.TransaksiQuery{
		PaginationQuery: base,
		Status:          c.Query("status"),
		DateFrom:        c.Query("date_from"),
		DateTo:          c.Query("date_to"),
		JadwalID:        uint(jadwalID),
	}

	transaksis, total, err := h.service.FindAll(query)
	if err != nil {
		return err
	}

	return utils.SuccessWithMeta(c, fiber.StatusOK, transaksis, dto.ListMeta{Total: total, Page: query.Page, Limit: query.Limit})
}

func (h *TransaksiHandler) FindByID(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	transaksi, err := h.service.FindByID(id)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, transaksi)
}

func (h *TransaksiHandler) Create(c *fiber.Ctx) error {
	var payload dto.TransaksiCreateRequest
	if err := c.BodyParser(&payload); err != nil {
		return err
	}
	if err := h.validator.Struct(payload); err != nil {
		return err
	}

	transaksi, err := h.service.Create(payload)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusCreated, transaksi)
}

func (h *TransaksiHandler) Update(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	var payload dto.TransaksiUpdateRequest
	if err := c.BodyParser(&payload); err != nil {
		return err
	}
	if err := h.validator.Struct(payload); err != nil {
		return err
	}

	transaksi, err := h.service.Update(id, payload)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, transaksi)
}

func (h *TransaksiHandler) Delete(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	if err := h.service.Delete(id); err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, fiber.Map{"message": "transaksi deleted"})
}
