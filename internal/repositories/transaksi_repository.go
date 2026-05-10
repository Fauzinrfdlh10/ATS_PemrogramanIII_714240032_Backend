package repositories

import (
	"backend/internal/dto"
	"backend/internal/models"
	"strings"
	"time"

	"gorm.io/gorm"
)

type TransaksiRepository struct {
	db *gorm.DB
}

func NewTransaksiRepository(db *gorm.DB) *TransaksiRepository {
	return &TransaksiRepository{db: db}
}

func (r *TransaksiRepository) FindAll(query dto.TransaksiQuery) ([]models.Transaksi, int64, error) {
	var transaksis []models.Transaksi
	var total int64

	stmt := r.db.Model(&models.Transaksi{}).Preload("Film").Preload("Studio").Preload("Jadwal")
	if query.Search != "" {
		stmt = stmt.Joins("JOIN films ON films.id = transaksis.film_id").
			Where("transaksis.order_id ILIKE ? OR films.title ILIKE ?", "%"+query.Search+"%", "%"+query.Search+"%")
	}
	if query.Status != "" {
		stmt = stmt.Where("transaksis.status = ?", query.Status)
	}
	if query.JadwalID > 0 {
		stmt = stmt.Where("transaksis.jadwal_id = ?", query.JadwalID)
	}
	if query.DateFrom != "" {
		stmt = stmt.Where("DATE(transaksis.created_at) >= ?", query.DateFrom)
	}
	if query.DateTo != "" {
		stmt = stmt.Where("DATE(transaksis.created_at) <= ?", query.DateTo)
	}

	if err := stmt.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orderBy := "transaksis.id DESC"
	if strings.EqualFold(query.Sort, "created_at:asc") {
		orderBy = "transaksis.created_at ASC"
	}
	if strings.EqualFold(query.Sort, "created_at:desc") {
		orderBy = "transaksis.created_at DESC"
	}

	err := stmt.Order(orderBy).
		Offset((query.Page - 1) * query.Limit).
		Limit(query.Limit).
		Find(&transaksis).Error

	return transaksis, total, err
}

func (r *TransaksiRepository) FindByID(id uint) (*models.Transaksi, error) {
	var transaksi models.Transaksi
	if err := r.db.Preload("Film").Preload("Studio").Preload("Jadwal").First(&transaksi, id).Error; err != nil {
		return nil, err
	}
	return &transaksi, nil
}

func (r *TransaksiRepository) FindByIDUnscoped(id uint) (*models.Transaksi, error) {
	var transaksi models.Transaksi
	if err := r.db.Unscoped().Preload("Film").Preload("Studio").Preload("Jadwal").First(&transaksi, id).Error; err != nil {
		return nil, err
	}
	return &transaksi, nil
}

func (r *TransaksiRepository) Create(transaksi *models.Transaksi) error {
	return r.db.Omit("Film", "Studio", "Jadwal").Create(transaksi).Error
}

func (r *TransaksiRepository) Update(transaksi *models.Transaksi) error {
	now := time.Now()
	return r.db.Exec(
		`UPDATE transaksis SET status=$1, updated_at=$2 WHERE id=$3 AND deleted_at IS NULL`,
		transaksi.Status, now, transaksi.ID,
	).Error
}

func (r *TransaksiRepository) Delete(id uint) error {
	return r.db.Delete(&models.Transaksi{}, id).Error
}

func (r *TransaksiRepository) HardDelete(id uint) error {
	return r.db.Unscoped().Delete(&models.Transaksi{}, id).Error
}

func (r *TransaksiRepository) Restore(id uint) (*models.Transaksi, error) {
	if err := r.db.Unscoped().Model(&models.Transaksi{}).Where("id = ?", id).Update("deleted_at", nil).Error; err != nil {
		return nil, err
	}
	return r.FindByID(id)
}

func (r *TransaksiRepository) Count() (int64, error) {
	var total int64
	return total, r.db.Model(&models.Transaksi{}).Count(&total).Error
}
