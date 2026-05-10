package dto

import "gorm.io/datatypes"

type StudioRequest struct {
	Name       string            `json:"name" validate:"required,min=2,max=255"`
	Capacity   int               `json:"capacity" validate:"required,gt=0"`
	Location   string            `json:"location" validate:"required,min=2,max=255"`
	SeatLayout datatypes.JSONMap `json:"seat_layout"`
}
