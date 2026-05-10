package repositories

import (
	"backend/internal/dto"
	"backend/internal/models"
	"strings"
	"time"

	"gorm.io/gorm"
)

type FilmRepository struct {
	db *gorm.DB
}

func NewFilmRepository(db *gorm.DB) *FilmRepository {
	return &FilmRepository{db: db}
}

func (r *FilmRepository) FindAll(query dto.PaginationQuery) ([]models.Film, int64, error) {
	var films []models.Film
	var total int64

	stmt := r.db.Model(&models.Film{})
	if query.Search != "" {
		stmt = stmt.Where("title ILIKE ?", "%"+query.Search+"%")
	}

	if err := stmt.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orderBy := "id DESC"
	if strings.EqualFold(query.Sort, "created_at:asc") {
		orderBy = "created_at ASC"
	}
	if strings.EqualFold(query.Sort, "created_at:desc") {
		orderBy = "created_at DESC"
	}

	err := stmt.Order(orderBy).
		Offset((query.Page - 1) * query.Limit).
		Limit(query.Limit).
		Find(&films).Error

	return films, total, err
}

func (r *FilmRepository) FindByID(id uint) (*models.Film, error) {
	var film models.Film
	if err := r.db.First(&film, id).Error; err != nil {
		return nil, err
	}
	return &film, nil
}

func (r *FilmRepository) FindByIDUnscoped(id uint) (*models.Film, error) {
	var film models.Film
	if err := r.db.Unscoped().First(&film, id).Error; err != nil {
		return nil, err
	}
	return &film, nil
}

func (r *FilmRepository) Create(film *models.Film) error {
	return r.db.Create(film).Error
}

func (r *FilmRepository) Update(film *models.Film) error {
	now := time.Now()
	return r.db.Exec(
		`UPDATE films SET title=$1, genre=$2, duration_minutes=$3, rating=$4, release_date=$5, description=$6, poster_url=$7, updated_at=$8 WHERE id=$9 AND deleted_at IS NULL`,
		film.Title, film.Genre, film.DurationMinutes, film.Rating, film.ReleaseDate, film.Description, film.PosterURL, now, film.ID,
	).Error
}

func (r *FilmRepository) Delete(id uint) error {
	return r.db.Delete(&models.Film{}, id).Error
}

func (r *FilmRepository) HardDelete(id uint) error {
	return r.db.Unscoped().Delete(&models.Film{}, id).Error
}

func (r *FilmRepository) Restore(id uint) (*models.Film, error) {
	if err := r.db.Unscoped().Model(&models.Film{}).Where("id = ?", id).Update("deleted_at", nil).Error; err != nil {
		return nil, err
	}
	return r.FindByID(id)
}

func (r *FilmRepository) Count() (int64, error) {
	var total int64
	return total, r.db.Model(&models.Film{}).Count(&total).Error
}
