package dto

type PaginationQuery struct {
	Page   int
	Limit  int
	Search string
	Sort   string
}

type JadwalQuery struct {
	PaginationQuery
	FilmID   uint
	StudioID uint
	Date     string
	DateFrom string
	DateTo   string
}

type TransaksiQuery struct {
	PaginationQuery
	Status   string
	DateFrom string
	DateTo   string
	JadwalID uint
}

type ListMeta struct {
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
}
