package services

import (
	"time"

	"backend/internal/cache"
	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

type FilmService struct {
	repo  *repositories.FilmRepository
	cache cache.Store
	audit *AuditService
}

func NewFilmService(repo *repositories.FilmRepository, cacheStore cache.Store, audit *AuditService) *FilmService {
	return &FilmService{repo: repo, cache: cacheStore, audit: audit}
}

func (s *FilmService) FindAll(query dto.PaginationQuery) ([]models.Film, int64, error) {
	cacheKey := makeListCacheKey("films", query)
	if cached, ok, err := cacheGet[struct {
		Data  []models.Film
		Total int64
	}](s.cache, cacheKey); err == nil && ok {
		return cached.Data, cached.Total, nil
	}

	items, total, err := s.repo.FindAll(query)
	if err == nil {
		cacheSet(s.cache, cacheKey, struct {
			Data  []models.Film
			Total int64
		}{Data: items, Total: total})
	}
	return items, total, err
}

func (s *FilmService) FindByID(id uint) (*models.Film, error) {
	return s.repo.FindByID(id)
}

func (s *FilmService) Create(actorID *uint, payload dto.FilmRequest) (*models.Film, error) {
	releaseDate, err := time.Parse("2006-01-02", payload.ReleaseDate)
	if err != nil {
		return nil, err
	}

	film := &models.Film{
		Title:           payload.Title,
		Genre:           payload.Genre,
		DurationMinutes: payload.DurationMinutes,
		Rating:          payload.Rating,
		ReleaseDate:     releaseDate,
		Description:     payload.Description,
		PosterURL:       payload.PosterURL,
	}

	if err := s.repo.Create(film); err != nil {
		return nil, err
	}
	cacheInvalidate(s.cache, "films:")
	if s.audit != nil {
		_ = s.audit.Log(actorID, "films", &film.ID, "create", map[string]any{"title": film.Title})
	}
	return film, nil
}

func (s *FilmService) Update(actorID *uint, id uint, payload dto.FilmRequest) (*models.Film, error) {
	film, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	oldTitle := film.Title
	oldPoster := film.PosterURL

	releaseDate, err := time.Parse("2006-01-02", payload.ReleaseDate)
	if err != nil {
		return nil, err
	}

	film.Title = payload.Title
	film.Genre = payload.Genre
	film.DurationMinutes = payload.DurationMinutes
	film.Rating = payload.Rating
	film.ReleaseDate = releaseDate
	film.Description = payload.Description
	film.PosterURL = payload.PosterURL

	if err := s.repo.Update(film); err != nil {
		return nil, err
	}
	cacheInvalidate(s.cache, "films:")
	if s.audit != nil {
		_ = s.audit.Log(actorID, "films", &film.ID, "update", map[string]any{
			"title":      map[string]any{"old": oldTitle, "new": film.Title},
			"poster_url": map[string]any{"old": oldPoster, "new": film.PosterURL},
		})
	}
	return film, nil
}

func (s *FilmService) Delete(actorID *uint, id uint, force bool) error {
	if force {
		if err := s.repo.HardDelete(id); err != nil {
			return err
		}
	} else {
		if err := s.repo.Delete(id); err != nil {
			return err
		}
	}
	cacheInvalidate(s.cache, "films:")
	if s.audit != nil {
		_ = s.audit.Log(actorID, "films", &id, "delete", map[string]any{"force": force})
	}
	return nil
}

func (s *FilmService) Restore(actorID *uint, id uint) (*models.Film, error) {
	film, err := s.repo.Restore(id)
	if err != nil {
		return nil, err
	}
	cacheInvalidate(s.cache, "films:")
	if s.audit != nil {
		_ = s.audit.Log(actorID, "films", &id, "restore", map[string]any{})
	}
	return film, nil
}
