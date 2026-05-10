package repositories

import (
	"backend/internal/dto"
	"backend/internal/models"

	"gorm.io/gorm"
)

type AuditLogRepository struct {
	db *gorm.DB
}

func NewAuditLogRepository(db *gorm.DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

func (r *AuditLogRepository) Create(log *models.AuditLog) error {
	return r.db.Create(log).Error
}

func (r *AuditLogRepository) FindAll(query dto.PaginationQuery, filters map[string]string) ([]models.AuditLog, int64, error) {
	var logs []models.AuditLog
	var total int64

	stmt := r.db.Model(&models.AuditLog{})
	for key, value := range filters {
		if value != "" {
			stmt = stmt.Where(key+" = ?", value)
		}
	}
	if err := stmt.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := stmt.Order("id DESC").Offset((query.Page-1)*query.Limit).Limit(query.Limit).Find(&logs).Error
	return logs, total, err
}
