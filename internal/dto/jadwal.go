package dto

import "gorm.io/datatypes"

type JadwalRequest struct {
	FilmID         uint              `json:"film_id" validate:"required,gt=0"`
	StudioID       uint              `json:"studio_id" validate:"required,gt=0"`
	Showtime       string            `json:"showtime" validate:"required,datetime=2006-01-02T15:04:05Z07:00"`
	TicketPrice    int64             `json:"ticket_price" validate:"required,gte=0"`
	AvailableSeats int               `json:"available_seats" validate:"required,gte=0"`
	Metadata       datatypes.JSONMap `json:"metadata"`
}
