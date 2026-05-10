package dto

type FilmRequest struct {
	Title           string `json:"title" validate:"required,min=2,max=255"`
	Genre           string `json:"genre" validate:"max=100"`
	DurationMinutes int    `json:"duration_minutes" validate:"required,gt=0"`
	Rating          string `json:"rating" validate:"max=20"`
	ReleaseDate     string `json:"release_date" validate:"required,datetime=2006-01-02"`
	Description     string `json:"description" validate:"max=1000"`
	PosterURL       string `json:"poster_url" validate:"omitempty,url,max=1024"`
}
