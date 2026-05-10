package seed

import (
	"fmt"
	"time"

	"backend/internal/models"

	"gorm.io/gorm"
)

type SeedCounts struct {
	Films      int64 `json:"films"`
	Studios    int64 `json:"studios"`
	Jadwals    int64 `json:"jadwals"`
	Transaksis int64 `json:"transaksis"`
}

func EnsureMinimumData(db *gorm.DB, dryRun bool) (SeedCounts, error) {
	filmsSeed := sampleFilms()
	studiosSeed := sampleStudios()
	jadwalsSeed := sampleJadwals()
	transaksiSeed := sampleTransaksis()

	var existingFilms, existingStudios, existingJadwals, existingTransaksis int64
	if err := db.Model(&models.Film{}).Count(&existingFilms).Error; err != nil {
		return SeedCounts{}, err
	}
	if err := db.Model(&models.Studio{}).Count(&existingStudios).Error; err != nil {
		return SeedCounts{}, err
	}
	if err := db.Model(&models.Jadwal{}).Count(&existingJadwals).Error; err != nil {
		return SeedCounts{}, err
	}
	if err := db.Model(&models.Transaksi{}).Count(&existingTransaksis).Error; err != nil {
		return SeedCounts{}, err
	}

	counts := SeedCounts{
		Films:      missingCount(existingFilms, len(filmsSeed)),
		Studios:    missingCount(existingStudios, len(studiosSeed)),
		Jadwals:    missingCount(existingJadwals, len(jadwalsSeed)),
		Transaksis: missingCount(existingTransaksis, len(transaksiSeed)),
	}

	if dryRun {
		return counts, nil
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		if counts.Films > 0 {
			if err := tx.Create(filmsSeed[:counts.Films]).Error; err != nil {
				return err
			}
		}
		if counts.Studios > 0 {
			if err := tx.Create(studiosSeed[:counts.Studios]).Error; err != nil {
				return err
			}
		}

		var films []models.Film
		var studios []models.Studio
		if err := tx.Order("id ASC").Find(&films).Error; err != nil {
			return err
		}
		if err := tx.Order("id ASC").Find(&studios).Error; err != nil {
			return err
		}
		if len(films) < 10 || len(studios) < 10 {
			return fmt.Errorf("seed prerequisites not satisfied")
		}

		if counts.Jadwals > 0 {
			jadwals := bindJadwals(films, studios)
			if err := tx.Create(jadwals[:counts.Jadwals]).Error; err != nil {
				return err
			}
		}

		var jadwals []models.Jadwal
		if err := tx.Order("id ASC").Find(&jadwals).Error; err != nil {
			return err
		}
		if len(jadwals) < 10 {
			return fmt.Errorf("jadwal seed prerequisites not satisfied")
		}

		if counts.Transaksis > 0 {
			transaksis := bindTransaksis(jadwals)
			if err := tx.Create(transaksis[:counts.Transaksis]).Error; err != nil {
				return err
			}
		}

		return nil
	})

	return counts, err
}

func missingCount(existing int64, desired int) int64 {
	if existing >= int64(desired) {
		return 0
	}

	return int64(desired) - existing
}

func sampleFilms() []models.Film {
	dates := []string{
		"2021-12-17", "2024-03-01", "2014-11-07", "2008-07-18", "2019-05-30",
		"2017-11-22", "2022-05-27", "2023-07-21", "2024-06-14", "2022-12-16",
	}
	titles := []struct {
		Title, Genre, Rating, Description string
		Duration                          int
	}{
		{"Spider-Man: No Way Home", "Action", "PG-13", "Peter Parker menghadapi multiverse yang kacau.", 148},
		{"Dune: Part Two", "Sci-Fi", "PG-13", "Paul Atreides melanjutkan perang di Arrakis.", 166},
		{"Interstellar", "Sci-Fi", "PG-13", "Perjalanan lintas galaksi untuk mencari rumah baru.", 169},
		{"The Dark Knight", "Action", "PG-13", "Batman melawan Joker di Gotham.", 152},
		{"Parasite", "Thriller", "R", "Kisah dua keluarga dengan jurang sosial yang tajam.", 132},
		{"Coco", "Animation", "PG", "Perjalanan musik dan keluarga di dunia arwah.", 105},
		{"Top Gun: Maverick", "Action", "PG-13", "Maverick kembali melatih pilot muda.", 130},
		{"Oppenheimer", "Drama", "R", "Drama biografi ilmuwan proyek Manhattan.", 180},
		{"Inside Out 2", "Animation", "PG", "Emosi baru hadir dalam masa remaja Riley.", 96},
		{"Avatar: The Way of Water", "Fantasy", "PG-13", "Keluarga Sully menghadapi ancaman baru di Pandora.", 192},
	}

	films := make([]models.Film, 0, len(titles))
	for index, item := range titles {
		releaseDate, _ := time.Parse("2006-01-02", dates[index])
		films = append(films, models.Film{
			Title:           item.Title,
			Genre:           item.Genre,
			DurationMinutes: item.Duration,
			Rating:          item.Rating,
			ReleaseDate:     releaseDate,
			Description:     item.Description,
		})
	}

	return films
}

func sampleStudios() []models.Studio {
	return []models.Studio{
		{Name: "Studio 1", Capacity: 120, Location: "Main Floor"},
		{Name: "Studio 2", Capacity: 100, Location: "Main Floor"},
		{Name: "Studio 3", Capacity: 90, Location: "Second Floor"},
		{Name: "Studio 4", Capacity: 80, Location: "Second Floor"},
		{Name: "Studio 5", Capacity: 110, Location: "Second Floor"},
		{Name: "Studio 6", Capacity: 95, Location: "West Wing"},
		{Name: "Studio 7", Capacity: 70, Location: "West Wing"},
		{Name: "Studio 8", Capacity: 60, Location: "East Wing"},
		{Name: "Studio 9", Capacity: 140, Location: "Premium Hall"},
		{Name: "IMAX", Capacity: 150, Location: "Premium Hall"},
	}
}

func sampleJadwals() []models.Jadwal {
	return make([]models.Jadwal, 10)
}

func bindJadwals(films []models.Film, studios []models.Studio) []models.Jadwal {
	showtimes := []string{
		"2026-06-01T10:00:00Z", "2026-06-01T13:00:00Z", "2026-06-01T16:00:00Z", "2026-06-01T19:00:00Z",
		"2026-06-02T10:30:00Z", "2026-06-02T13:30:00Z", "2026-06-02T16:30:00Z", "2026-06-02T19:30:00Z",
		"2026-06-03T15:00:00Z", "2026-06-03T20:00:00Z",
	}
	prices := []int64{50000, 55000, 48000, 50000, 47000, 45000, 52000, 58000, 60000, 75000}

	jadwals := make([]models.Jadwal, 0, 10)
	for index := range 10 {
		showtime, _ := time.Parse(time.RFC3339, showtimes[index])
		jadwals = append(jadwals, models.Jadwal{
			FilmID:         films[index].ID,
			StudioID:       studios[index].ID,
			Showtime:       showtime,
			TicketPrice:    prices[index],
			AvailableSeats: studios[index].Capacity,
		})
	}

	return jadwals
}

func sampleTransaksis() []models.Transaksi {
	return make([]models.Transaksi, 10)
}

func bindTransaksis(jadwals []models.Jadwal) []models.Transaksi {
	quantities := []int{2, 3, 1, 4, 2, 3, 2, 1, 5, 2}
	statuses := []string{"completed", "completed", "pending", "completed", "cancelled", "completed", "pending", "completed", "completed", "completed"}

	transaksis := make([]models.Transaksi, 0, 10)
	for index := range 10 {
		totalAmount := jadwals[index].TicketPrice * int64(quantities[index])
		transaksis = append(transaksis, models.Transaksi{
			OrderID:     fmt.Sprintf("TRX-202606%02d-%03d", (index/4)+1, index+1),
			JadwalID:    jadwals[index].ID,
			FilmID:      jadwals[index].FilmID,
			StudioID:    jadwals[index].StudioID,
			TicketPrice: jadwals[index].TicketPrice,
			Quantity:    quantities[index],
			TotalAmount: totalAmount,
			Status:      statuses[index],
		})
	}

	return transaksis
}
