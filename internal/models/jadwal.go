package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Jadwal struct {
	ID             uint              `json:"id" gorm:"primaryKey"`
	FilmID         uint              `json:"film_id" gorm:"not null;index"`
	StudioID       uint              `json:"studio_id" gorm:"not null;index"`
	Showtime       time.Time         `json:"showtime" gorm:"not null;index"`
	TicketPrice    int64             `json:"ticket_price" gorm:"not null"`
	AvailableSeats int               `json:"available_seats" gorm:"not null"`
	Metadata       datatypes.JSONMap `json:"metadata,omitempty" gorm:"type:jsonb"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	DeletedAt      gorm.DeletedAt    `json:"deleted_at,omitempty" gorm:"index"`
	Film           Film              `json:"film" gorm:"foreignKey:FilmID"`
	Studio         Studio            `json:"studio" gorm:"foreignKey:StudioID"`
}

func (Jadwal) TableName() string {
	return "jadwals"
}
