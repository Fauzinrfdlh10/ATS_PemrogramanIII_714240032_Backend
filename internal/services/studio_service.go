package services

import (
	"backend/internal/cache"
	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

type StudioService struct {
	repo  *repositories.StudioRepository
	cache cache.Store
	audit *AuditService
}

func NewStudioService(repo *repositories.StudioRepository, cacheStore cache.Store, audit *AuditService) *StudioService {
	return &StudioService{repo: repo, cache: cacheStore, audit: audit}
}

func (s *StudioService) FindAll(query dto.PaginationQuery) ([]models.Studio, int64, error) {
	cacheKey := makeListCacheKey("studios", query)
	if cached, ok, err := cacheGet[struct {
		Data  []models.Studio
		Total int64
	}](s.cache, cacheKey); err == nil && ok {
		return cached.Data, cached.Total, nil
	}

	items, total, err := s.repo.FindAll(query)
	if err == nil {
		cacheSet(s.cache, cacheKey, struct {
			Data  []models.Studio
			Total int64
		}{Data: items, Total: total})
	}
	return items, total, err
}

func (s *StudioService) FindByID(id uint) (*models.Studio, error) {
	return s.repo.FindByID(id)
}

func (s *StudioService) Create(actorID *uint, payload dto.StudioRequest) (*models.Studio, error) {
	studio := &models.Studio{
		Name:       payload.Name,
		Capacity:   payload.Capacity,
		Location:   payload.Location,
		SeatLayout: payload.SeatLayout,
	}

	if err := s.repo.Create(studio); err != nil {
		return nil, err
	}
	cacheInvalidate(s.cache, "studios:")
	if s.audit != nil {
		_ = s.audit.Log(actorID, "studios", &studio.ID, "create", map[string]any{"name": studio.Name})
	}
	return studio, nil
}

func (s *StudioService) Update(actorID *uint, id uint, payload dto.StudioRequest) (*models.Studio, error) {
	studio, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	studio.Name = payload.Name
	studio.Capacity = payload.Capacity
	studio.Location = payload.Location
	studio.SeatLayout = payload.SeatLayout

	if err := s.repo.Update(studio); err != nil {
		return nil, err
	}
	cacheInvalidate(s.cache, "studios:")
	if s.audit != nil {
		_ = s.audit.Log(actorID, "studios", &studio.ID, "update", map[string]any{"name": studio.Name})
	}
	return studio, nil
}

func (s *StudioService) Delete(actorID *uint, id uint, force bool) error {
	var err error
	if force {
		err = s.repo.HardDelete(id)
	} else {
		err = s.repo.Delete(id)
	}
	if err != nil {
		return err
	}
	cacheInvalidate(s.cache, "studios:")
	if s.audit != nil {
		_ = s.audit.Log(actorID, "studios", &id, "delete", map[string]any{"force": force})
	}
	return nil
}

func (s *StudioService) Restore(actorID *uint, id uint) (*models.Studio, error) {
	studio, err := s.repo.Restore(id)
	if err != nil {
		return nil, err
	}
	cacheInvalidate(s.cache, "studios:")
	if s.audit != nil {
		_ = s.audit.Log(actorID, "studios", &id, "restore", map[string]any{})
	}
	return studio, nil
}
