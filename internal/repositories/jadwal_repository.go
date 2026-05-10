package repositories

import (
	"backend/internal/dto"
	"backend/internal/models"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type JadwalRepository struct {
	db *gorm.DB
}

func NewJadwalRepository(db *gorm.DB) *JadwalRepository {
	return &JadwalRepository{db: db}
}

func (r *JadwalRepository) FindAll(query dto.JadwalQuery) ([]models.Jadwal, int64, error) {
	var jadwals []models.Jadwal
	var total int64

	stmt := r.db.Model(&models.Jadwal{}).Preload("Film").Preload("Studio")

	if query.Search != "" {
		stmt = stmt.Joins("JOIN films ON films.id = jadwals.film_id").Where("films.title ILIKE ?", "%"+query.Search+"%")
	}
	if query.FilmID > 0 {
		stmt = stmt.Where("jadwals.film_id = ?", query.FilmID)
	}
	if query.StudioID > 0 {
		stmt = stmt.Where("jadwals.studio_id = ?", query.StudioID)
	}
	if query.Date != "" {
		stmt = stmt.Where("DATE(jadwals.showtime) = ?", query.Date)
	}
	if query.DateFrom != "" {
		stmt = stmt.Where("DATE(jadwals.showtime) >= ?", query.DateFrom)
	}
	if query.DateTo != "" {
		stmt = stmt.Where("DATE(jadwals.showtime) <= ?", query.DateTo)
	}

	if err := stmt.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orderBy := "jadwals.showtime ASC"
	if strings.EqualFold(query.Sort, "created_at:desc") {
		orderBy = "jadwals.created_at DESC"
	}
	if strings.EqualFold(query.Sort, "created_at:asc") {
		orderBy = "jadwals.created_at ASC"
	}

	err := stmt.Order(orderBy).
		Offset((query.Page - 1) * query.Limit).
		Limit(query.Limit).
		Find(&jadwals).Error

	return jadwals, total, err
}

func (r *JadwalRepository) FindByID(id uint) (*models.Jadwal, error) {
	var jadwal models.Jadwal
	if err := r.db.Preload("Film").Preload("Studio").First(&jadwal, id).Error; err != nil {
		return nil, err
	}
	return &jadwal, nil
}

func (r *JadwalRepository) FindByIDUnscoped(id uint) (*models.Jadwal, error) {
	var jadwal models.Jadwal
	if err := r.db.Unscoped().Preload("Film").Preload("Studio").First(&jadwal, id).Error; err != nil {
		return nil, err
	}
	return &jadwal, nil
}

func (r *JadwalRepository) Create(jadwal *models.Jadwal) error {
	return r.db.Omit("Film", "Studio").Create(jadwal).Error
}

func (r *JadwalRepository) Update(jadwal *models.Jadwal) error {
	now := time.Now()
	return r.db.Exec(
		`UPDATE jadwals SET film_id=$1, studio_id=$2, showtime=$3, ticket_price=$4, available_seats=$5, metadata=$6, updated_at=$7 WHERE id=$8 AND deleted_at IS NULL`,
		jadwal.FilmID, jadwal.StudioID, jadwal.Showtime, jadwal.TicketPrice, jadwal.AvailableSeats, jadwal.Metadata, now, jadwal.ID,
	).Error
}

func (r *JadwalRepository) Delete(id uint) error {
	return r.db.Delete(&models.Jadwal{}, id).Error
}

func (r *JadwalRepository) HardDelete(id uint) error {
	return r.db.Unscoped().Delete(&models.Jadwal{}, id).Error
}

func (r *JadwalRepository) Restore(id uint) (*models.Jadwal, error) {
	if err := r.db.Unscoped().Model(&models.Jadwal{}).Where("id = ?", id).Update("deleted_at", nil).Error; err != nil {
		return nil, err
	}
	return r.FindByID(id)
}

func (r *JadwalRepository) FindByIDForUpdate(tx *gorm.DB, id uint) (*models.Jadwal, error) {
	var jadwal models.Jadwal
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&jadwal, id).Error; err != nil {
		return nil, err
	}
	return &jadwal, nil
}

func (r *JadwalRepository) UpdateInTx(tx *gorm.DB, jadwal *models.Jadwal) error {
	now := time.Now()
	return tx.Exec(
		`UPDATE jadwals SET available_seats=$1, updated_at=$2 WHERE id=$3 AND deleted_at IS NULL`,
		jadwal.AvailableSeats, now, jadwal.ID,
	).Error
}

func (r *JadwalRepository) Count() (int64, error) {
	var total int64
	return total, r.db.Model(&models.Jadwal{}).Count(&total).Error
}
