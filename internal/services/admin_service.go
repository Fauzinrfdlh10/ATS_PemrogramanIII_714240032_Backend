package services

import (
	"encoding/json"
	"fmt"
	"time"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/seed"

	"gorm.io/gorm"
)

type AdminService struct {
	db               *gorm.DB
	filmService      *FilmService
	studioService    *StudioService
	jadwalService    *JadwalService
	transaksiService *TransaksiService
}

type MetricsResponse struct {
	TotalTransactions int64            `json:"total_transactions"`
	RevenueLast7Days  int64            `json:"revenue_last_7_days"`
	TopFilmsByRevenue []map[string]any `json:"top_films_by_revenue"`
	TableCounts       map[string]int64 `json:"table_counts"`
}

func NewAdminService(
	db *gorm.DB,
	filmService *FilmService,
	studioService *StudioService,
	jadwalService *JadwalService,
	transaksiService *TransaksiService,
) *AdminService {
	return &AdminService{
		db:               db,
		filmService:      filmService,
		studioService:    studioService,
		jadwalService:    jadwalService,
		transaksiService: transaksiService,
	}
}

func (s *AdminService) RunSeed(request dto.SeedRunRequest) (map[string]any, error) {
	counts, err := seed.EnsureMinimumData(s.db, request.DryRun)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"seeded":  counts,
		"dry_run": request.DryRun,
	}, nil
}

func (s *AdminService) GetMetrics() (*MetricsResponse, error) {
	response := &MetricsResponse{
		TopFilmsByRevenue: []map[string]any{},
		TableCounts:       map[string]int64{},
	}

	if err := s.db.Model(&models.Transaksi{}).Count(&response.TotalTransactions).Error; err != nil {
		return nil, err
	}

	type revenueRow struct {
		Revenue int64
	}
	var revenue revenueRow
	if err := s.db.Raw(
		`SELECT COALESCE(SUM(total_amount), 0) AS revenue FROM transaksis WHERE created_at >= NOW() - INTERVAL '7 days'`,
	).Scan(&revenue).Error; err != nil {
		return nil, err
	}
	response.RevenueLast7Days = revenue.Revenue

	type topFilmRow struct {
		FilmID  uint
		Title   string
		Revenue int64
	}
	var topRows []topFilmRow
	if err := s.db.Raw(`
		SELECT transaksis.film_id AS film_id, films.title AS title, COALESCE(SUM(transaksis.total_amount), 0) AS revenue
		FROM transaksis
		JOIN films ON films.id = transaksis.film_id
		GROUP BY transaksis.film_id, films.title
		ORDER BY revenue DESC
		LIMIT 5
	`).Scan(&topRows).Error; err != nil {
		return nil, err
	}
	for _, row := range topRows {
		response.TopFilmsByRevenue = append(response.TopFilmsByRevenue, map[string]any{
			"film_id": row.FilmID,
			"title":   row.Title,
			"revenue": row.Revenue,
		})
	}

	for table, model := range map[string]any{
		"films":      &models.Film{},
		"studios":    &models.Studio{},
		"jadwals":    &models.Jadwal{},
		"transaksis": &models.Transaksi{},
	} {
		var total int64
		if err := s.db.Model(model).Count(&total).Error; err != nil {
			return nil, err
		}
		response.TableCounts[table] = total
	}

	return response, nil
}

func (s *AdminService) ImportJSON(request dto.ImportRequest) (map[string]any, error) {
	jobID := fmt.Sprintf("job-%d", time.Now().UnixNano())

	err := s.db.Transaction(func(tx *gorm.DB) error {
		switch request.Resource {
		case "films":
			for _, item := range request.Payload {
				var payload dto.FilmRequest
				raw, _ := json.Marshal(item)
				if err := json.Unmarshal(raw, &payload); err != nil {
					return err
				}
				if _, err := s.filmService.Create(nil, payload); err != nil {
					return err
				}
			}
		case "studios":
			for _, item := range request.Payload {
				var payload dto.StudioRequest
				raw, _ := json.Marshal(item)
				if err := json.Unmarshal(raw, &payload); err != nil {
					return err
				}
				if _, err := s.studioService.Create(nil, payload); err != nil {
					return err
				}
			}
		case "jadwals":
			for _, item := range request.Payload {
				var payload dto.JadwalRequest
				raw, _ := json.Marshal(item)
				if err := json.Unmarshal(raw, &payload); err != nil {
					return err
				}
				if _, err := s.jadwalService.Create(nil, payload); err != nil {
					return err
				}
			}
		case "transaksis":
			for _, item := range request.Payload {
				var payload dto.TransaksiCreateRequest
				raw, _ := json.Marshal(item)
				if err := json.Unmarshal(raw, &payload); err != nil {
					return err
				}
				if _, err := s.transaksiService.Create(payload); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("unsupported resource")
		}

		_ = tx
		return nil
	})
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"job_id":   jobID,
		"resource": request.Resource,
		"count":    len(request.Payload),
		"async":    request.Async,
	}, nil
}
