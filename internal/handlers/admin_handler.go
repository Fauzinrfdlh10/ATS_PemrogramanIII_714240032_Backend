package handlers

import (
	"backend/internal/dto"
	"backend/internal/services"
	"backend/internal/utils"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type AdminHandler struct {
	service      *services.AdminService
	auditService *services.AuditService
	validator    *validator.Validate
}

func NewAdminHandler(service *services.AdminService, auditService *services.AuditService) *AdminHandler {
	return &AdminHandler{service: service, auditService: auditService, validator: validator.New()}
}

func (h *AdminHandler) RunSeed(c *fiber.Ctx) error {
	var payload dto.SeedRunRequest
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&payload); err != nil {
			return err
		}
	}

	result, err := h.service.RunSeed(payload)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, result)
}

func (h *AdminHandler) ImportJSON(c *fiber.Ctx) error {
	var payload dto.ImportRequest
	if err := c.BodyParser(&payload); err != nil {
		return err
	}
	if err := h.validator.Struct(payload); err != nil {
		return err
	}

	result, err := h.service.ImportJSON(payload)
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, result)
}

func (h *AdminHandler) Metrics(c *fiber.Ctx) error {
	result, err := h.service.GetMetrics()
	if err != nil {
		return err
	}

	return utils.Success(c, fiber.StatusOK, result)
}

func (h *AdminHandler) AuditLogs(c *fiber.Ctx) error {
	query := parsePagination(c)

	filters := map[string]string{
		"actor_id":      c.Query("actor_id"),
		"resource":      c.Query("resource_type"),
		"resource_id":   c.Query("resource_id"),
		"action":        c.Query("action"),
	}

	logs, total, err := h.auditService.FindAll(query, filters)
	if err != nil {
		return err
	}

	return utils.SuccessWithMeta(c, fiber.StatusOK, logs, dto.ListMeta{Total: total, Page: query.Page, Limit: query.Limit})
}
