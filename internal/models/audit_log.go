package models

import (
	"time"

	"gorm.io/datatypes"
)

type AuditLog struct {
	ID         uint              `json:"id" gorm:"primaryKey"`
	ActorID    *uint             `json:"actor_id,omitempty"`
	Resource   string            `json:"resource" gorm:"size:50;not null;index"`
	ResourceID *uint             `json:"resource_id,omitempty" gorm:"index"`
	Action     string            `json:"action" gorm:"size:20;not null;index"`
	Changes    datatypes.JSONMap `json:"changes,omitempty" gorm:"type:jsonb"`
	CreatedAt  time.Time         `json:"created_at"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}
