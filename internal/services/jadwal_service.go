package services

import (
	"time"

	"backend/internal/cache"
	"backend/internal/dto"
	"backend/internal/middleware"
	"backend/internal/models"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
)

type JadwalService struct {
	repo       *repositories.JadwalRepository
	filmRepo   *repositories.FilmRepository
	studioRepo *repositories.StudioRepository
	cache      cache.Store
	audit      *AuditService
}

func NewJadwalService(repo *repositories.JadwalRepository, filmRepo *repositories.FilmRepository, studioRepo *repositories.StudioRepository, cacheStore cache.Store, audit *AuditService) *JadwalService {
	return &JadwalService{repo: repo, filmRepo: filmRepo, studioRepo: studioRepo, cache: cacheStore, audit: audit}
}

func (s *JadwalService) FindAll(query dto.JadwalQuery) ([]models.Jadwal, int64, error) {
	cacheKey := makeListCacheKey("jadwals", query)
	if cached, ok, err := cacheGet[struct {
		Data  []models.Jadwal
		Total int64
	}](s.cache, cacheKey); err == nil && ok {
		return cached.Data, cached.Total, nil
	}

	items, total, err := s.repo.FindAll(query)
	if err == nil {
		cacheSet(s.cache, cacheKey, struct {
			Data  []models.Jadwal
			Total int64
		}{Data: items, Total: total})
	}
	return items, total, err
}

func (s *JadwalService) FindByID(id uint) (*models.Jadwal, error) {
	return s.repo.FindByID(id)
}

func (s *JadwalService) Create(actorID *uint, payload dto.JadwalRequest) (*models.Jadwal, error) {
	if _, err := s.filmRepo.FindByID(payload.FilmID); err != nil {
		return nil, middleware.NewAppError(fiber.StatusBadRequest, "FILM_NOT_FOUND", "film_id is invalid", nil)
	}

	studio, err := s.studioRepo.FindByID(payload.StudioID)
	if err != nil {
		return nil, middleware.NewAppError(fiber.StatusBadRequest, "STUDIO_NOT_FOUND", "studio_id is invalid", nil)
	}

	if payload.AvailableSeats > studio.Capacity {
		return nil, middleware.NewAppError(fiber.StatusBadRequest, "INVALID_SEAT_CAPACITY", "available_seats exceeds studio capacity", nil)
	}

	showtime, err := time.Parse(time.RFC3339, payload.Showtime)
	if err != nil {
		return nil, err
	}

	jadwal := &models.Jadwal{
		FilmID:         payload.FilmID,
		StudioID:       payload.StudioID,
		Showtime:       showtime,
		TicketPrice:    payload.TicketPrice,
		AvailableSeats: payload.AvailableSeats,
		Metadata:       payload.Metadata,
	}

	if err := s.repo.Create(jadwal); err != nil {
		return nil, err
	}
	cacheInvalidate(s.cache, "jadwals:")
	if s.audit != nil {
		_ = s.audit.Log(actorID, "jadwals", &jadwal.ID, "create", map[string]any{"film_id": jadwal.FilmID})
	}
	return jadwal, nil
}

func (s *JadwalService) Update(actorID *uint, id uint, payload dto.JadwalRequest) (*models.Jadwal, error) {
	jadwal, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if _, err := s.filmRepo.FindByID(payload.FilmID); err != nil {
		return nil, middleware.NewAppError(fiber.StatusBadRequest, "FILM_NOT_FOUND", "film_id is invalid", nil)
	}

	studio, err := s.studioRepo.FindByID(payload.StudioID)
	if err != nil {
		return nil, middleware.NewAppError(fiber.StatusBadRequest, "STUDIO_NOT_FOUND", "studio_id is invalid", nil)
	}

	if payload.AvailableSeats > studio.Capacity {
		return nil, middleware.NewAppError(fiber.StatusBadRequest, "INVALID_SEAT_CAPACITY", "available_seats exceeds studio capacity", nil)
	}

	showtime, err := time.Parse(time.RFC3339, payload.Showtime)
	if err != nil {
		return nil, err
	}

	jadwal.FilmID = payload.FilmID
	jadwal.StudioID = payload.StudioID
	jadwal.Showtime = showtime
	jadwal.TicketPrice = payload.TicketPrice
	jadwal.AvailableSeats = payload.AvailableSeats
	jadwal.Metadata = payload.Metadata

	if err := s.repo.Update(jadwal); err != nil {
		return nil, err
	}
	cacheInvalidate(s.cache, "jadwals:")
	if s.audit != nil {
		_ = s.audit.Log(actorID, "jadwals", &jadwal.ID, "update", map[string]any{"film_id": jadwal.FilmID})
	}
	return jadwal, nil
}

func (s *JadwalService) Delete(actorID *uint, id uint, force bool) error {
	var err error
	if force {
		err = s.repo.HardDelete(id)
	} else {
		err = s.repo.Delete(id)
	}
	if err != nil {
		return err
	}
	cacheInvalidate(s.cache, "jadwals:")
	if s.audit != nil {
		_ = s.audit.Log(actorID, "jadwals", &id, "delete", map[string]any{"force": force})
	}
	return nil
}

func (s *JadwalService) Restore(actorID *uint, id uint) (*models.Jadwal, error) {
	jadwal, err := s.repo.Restore(id)
	if err != nil {
		return nil, err
	}
	cacheInvalidate(s.cache, "jadwals:")
	if s.audit != nil {
		_ = s.audit.Log(actorID, "jadwals", &id, "restore", map[string]any{})
	}
	return jadwal, nil
}
