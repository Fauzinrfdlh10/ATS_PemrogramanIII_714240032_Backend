package models

import (
	"time"

	"gorm.io/gorm"
)

type Film struct {
	ID              uint           `json:"id" gorm:"primaryKey"`
	Title           string         `json:"title" gorm:"size:255;not null;uniqueIndex"`
	Genre           string         `json:"genre" gorm:"size:100"`
	DurationMinutes int            `json:"duration_minutes" gorm:"not null"`
	Rating          string         `json:"rating" gorm:"size:20"`
	ReleaseDate     time.Time      `json:"release_date" gorm:"type:date;not null"`
	Description     string         `json:"description" gorm:"type:text"`
	PosterURL       string         `json:"poster_url" gorm:"size:1024"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

func (Film) TableName() string {
	return "films"
}
