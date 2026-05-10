package dto

import "gorm.io/datatypes"

type TransaksiCreateRequest struct {
	OrderID     string            `json:"order_id" validate:"omitempty,min=4,max=100"`
	JadwalID    uint              `json:"jadwal_id" validate:"required,gt=0"`
	TicketPrice *int64            `json:"ticket_price" validate:"omitempty,gte=0"`
	Quantity    int               `json:"quantity" validate:"required,gt=0"`
	Status      string            `json:"status" validate:"omitempty,oneof=pending completed cancelled"`
	Notes       string            `json:"notes" validate:"omitempty,max=500"`
	Metadata    datatypes.JSONMap `json:"metadata"`
}

type TransaksiUpdateRequest struct {
	Status string `json:"status" validate:"required,oneof=pending completed cancelled"`
}
