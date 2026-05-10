package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Transaksi struct {
	ID          uint              `json:"id" gorm:"primaryKey"`
	OrderID     string            `json:"order_id" gorm:"size:100;not null;uniqueIndex:idx_transaksis_order_id"`
	JadwalID    uint              `json:"jadwal_id" gorm:"not null"`
	FilmID      uint              `json:"film_id" gorm:"not null"`
	StudioID    uint              `json:"studio_id" gorm:"not null"`
	TicketPrice int64             `json:"ticket_price" gorm:"not null"`
	Quantity    int               `json:"quantity" gorm:"not null"`
	TotalAmount int64             `json:"total_amount" gorm:"not null"`
	Status      string            `json:"status" gorm:"size:50;not null;index"`
	Metadata    datatypes.JSONMap `json:"metadata,omitempty" gorm:"type:jsonb"`
	CreatedByID *uint             `json:"created_by_id,omitempty"`
	CreatedAt   time.Time         `json:"created_at" gorm:"index"`
	UpdatedAt   time.Time         `json:"updated_at"`
	DeletedAt   gorm.DeletedAt    `json:"deleted_at,omitempty" gorm:"index"`
	Jadwal      Jadwal            `json:"jadwal" gorm:"foreignKey:JadwalID"`
	Film        Film              `json:"film" gorm:"foreignKey:FilmID"`
	Studio      Studio            `json:"studio" gorm:"foreignKey:StudioID"`
}

func (Transaksi) TableName() string {
	return "transaksis"
}
