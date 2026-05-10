package repositories

import (
	"backend/internal/dto"
	"backend/internal/models"
	"strings"
	"time"

	"gorm.io/gorm"
)

type StudioRepository struct {
	db *gorm.DB
}

func NewStudioRepository(db *gorm.DB) *StudioRepository {
	return &StudioRepository{db: db}
}

func (r *StudioRepository) FindAll(query dto.PaginationQuery) ([]models.Studio, int64, error) {
	var studios []models.Studio
	var total int64

	stmt := r.db.Model(&models.Studio{})
	if query.Search != "" {
		stmt = stmt.Where("name ILIKE ?", "%"+query.Search+"%")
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
		Find(&studios).Error

	return studios, total, err
}

func (r *StudioRepository) FindByID(id uint) (*models.Studio, error) {
	var studio models.Studio
	if err := r.db.First(&studio, id).Error; err != nil {
		return nil, err
	}
	return &studio, nil
}

func (r *StudioRepository) FindByIDUnscoped(id uint) (*models.Studio, error) {
	var studio models.Studio
	if err := r.db.Unscoped().First(&studio, id).Error; err != nil {
		return nil, err
	}
	return &studio, nil
}

func (r *StudioRepository) Create(studio *models.Studio) error {
	return r.db.Create(studio).Error
}

func (r *StudioRepository) Update(studio *models.Studio) error {
	now := time.Now()
	return r.db.Exec(
		`UPDATE studios SET name=$1, capacity=$2, location=$3, seat_layout=$4, updated_at=$5 WHERE id=$6 AND deleted_at IS NULL`,
		studio.Name, studio.Capacity, studio.Location, studio.SeatLayout, now, studio.ID,
	).Error
}

func (r *StudioRepository) Delete(id uint) error {
	return r.db.Delete(&models.Studio{}, id).Error
}

func (r *StudioRepository) HardDelete(id uint) error {
	return r.db.Unscoped().Delete(&models.Studio{}, id).Error
}

func (r *StudioRepository) Restore(id uint) (*models.Studio, error) {
	if err := r.db.Unscoped().Model(&models.Studio{}).Where("id = ?", id).Update("deleted_at", nil).Error; err != nil {
		return nil, err
	}
	return r.FindByID(id)
}

func (r *StudioRepository) Count() (int64, error) {
	var total int64
	return total, r.db.Model(&models.Studio{}).Count(&total).Error
}
