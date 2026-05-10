package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Studio struct {
	ID         uint              `json:"id" gorm:"primaryKey"`
	Name       string            `json:"name" gorm:"size:255;not null;uniqueIndex"`
	Capacity   int               `json:"capacity" gorm:"not null"`
	Location   string            `json:"location" gorm:"size:255;not null"`
	SeatLayout datatypes.JSONMap `json:"seat_layout,omitempty" gorm:"type:jsonb"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
	DeletedAt  gorm.DeletedAt    `json:"deleted_at,omitempty" gorm:"index"`
}

func (Studio) TableName() string {
	return "studios"
}
