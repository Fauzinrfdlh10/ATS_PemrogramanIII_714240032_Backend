package handlers

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"backend/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

func newTestApp() *fiber.App {
	return fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
	})
}

func TestFilmCreateValidationFails(t *testing.T) {
	app := newTestApp()
	handler := NewFilmHandler(nil)
	app.Post("/films", handler.Create)

	req := httptest.NewRequest("POST", "/films", bytes.NewBufferString(`{"genre":"Action"}`))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", fiber.StatusBadRequest, resp.StatusCode)
	}
}

func TestTransaksiCreateValidationFails(t *testing.T) {
	app := newTestApp()
	handler := NewTransaksiHandler(nil)
	app.Post("/transaksis", handler.Create)

	body, _ := json.Marshal(map[string]any{
		"jadwal_id": 1,
		"quantity":  0,
	})
	req := httptest.NewRequest("POST", "/transaksis", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", fiber.StatusBadRequest, resp.StatusCode)
	}
}

func TestAdminImportValidationFails(t *testing.T) {
	app := newTestApp()
	handler := NewAdminHandler(nil, nil)
	app.Post("/admin/import", handler.ImportJSON)

	body, _ := json.Marshal(map[string]any{
		"resource": "invalid",
		"payload":  []map[string]any{},
	})
	req := httptest.NewRequest("POST", "/admin/import", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", fiber.StatusBadRequest, resp.StatusCode)
	}
}
