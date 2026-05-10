package services

import (
	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"

	"gorm.io/datatypes"
)

type AuditService struct {
	repo *repositories.AuditLogRepository
}

func NewAuditService(repo *repositories.AuditLogRepository) *AuditService {
	return &AuditService{repo: repo}
}

func (s *AuditService) Log(actorID *uint, resource string, resourceID *uint, action string, changes map[string]any) error {
	log := &models.AuditLog{
		ActorID:    actorID,
		Resource:   resource,
		ResourceID: resourceID,
		Action:     action,
		Changes:    datatypes.JSONMap(changes),
	}
	return s.repo.Create(log)
}

func (s *AuditService) FindAll(query dto.PaginationQuery, filters map[string]string) ([]models.AuditLog, int64, error) {
	return s.repo.FindAll(query, filters)
}
