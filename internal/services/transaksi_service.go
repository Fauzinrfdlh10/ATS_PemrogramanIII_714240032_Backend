package services

import (
	"fmt"
	"time"

	"backend/internal/dto"
	"backend/internal/middleware"
	"backend/internal/models"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type TransaksiService struct {
	db         *gorm.DB
	repo       *repositories.TransaksiRepository
	jadwalRepo *repositories.JadwalRepository
	filmRepo   *repositories.FilmRepository
	studioRepo *repositories.StudioRepository
}

func NewTransaksiService(
	db *gorm.DB,
	repo *repositories.TransaksiRepository,
	jadwalRepo *repositories.JadwalRepository,
	filmRepo *repositories.FilmRepository,
	studioRepo *repositories.StudioRepository,
) *TransaksiService {
	return &TransaksiService{
		db:         db,
		repo:       repo,
		jadwalRepo: jadwalRepo,
		filmRepo:   filmRepo,
		studioRepo: studioRepo,
	}
}

func (s *TransaksiService) FindAll(query dto.TransaksiQuery) ([]models.Transaksi, int64, error) {
	return s.repo.FindAll(query)
}

func (s *TransaksiService) FindByID(id uint) (*models.Transaksi, error) {
	return s.repo.FindByID(id)
}

func (s *TransaksiService) Create(payload dto.TransaksiCreateRequest) (*models.Transaksi, error) {
	var transaksi *models.Transaksi

	err := s.db.Transaction(func(tx *gorm.DB) error {
		jadwal, err := s.jadwalRepo.FindByIDForUpdate(tx, payload.JadwalID)
		if err != nil {
			return middleware.NewAppError(fiber.StatusBadRequest, "JADWAL_NOT_FOUND", "jadwal_id is invalid", nil)
		}

		if jadwal.AvailableSeats < payload.Quantity {
			return middleware.NewAppError(fiber.StatusBadRequest, "INSUFFICIENT_SEATS", "available seats are not enough", nil)
		}

		if payload.TicketPrice != nil && *payload.TicketPrice != jadwal.TicketPrice {
			return middleware.NewAppError(fiber.StatusBadRequest, "PRICE_MISMATCH", "ticket_price does not match current jadwal price", nil)
		}

		orderID := payload.OrderID
		if orderID == "" {
			orderID = fmt.Sprintf("TRX-%s-%04d", time.Now().Format("20060102"), time.Now().UnixNano()%10000)
		}

		status := payload.Status
		if status == "" {
			status = "completed"
		}

		totalAmount := jadwal.TicketPrice * int64(payload.Quantity)
		transaksi = &models.Transaksi{
			OrderID:     orderID,
			JadwalID:    jadwal.ID,
			FilmID:      jadwal.FilmID,
			StudioID:    jadwal.StudioID,
			TicketPrice: jadwal.TicketPrice,
			Quantity:    payload.Quantity,
			TotalAmount: totalAmount,
			Status:      status,
		}

		if err := tx.Create(transaksi).Error; err != nil {
			return err
		}

		jadwal.AvailableSeats -= payload.Quantity
		if err := s.jadwalRepo.UpdateInTx(tx, jadwal); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	result, err := s.repo.FindByID(transaksi.ID)
	if err != nil {
		return transaksi, nil
	}

	return result, nil
}

func (s *TransaksiService) Update(id uint, payload dto.TransaksiUpdateRequest) (*models.Transaksi, error) {
	transaksi, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	transaksi.Status = payload.Status

	return transaksi, s.repo.Update(transaksi)
}

func (s *TransaksiService) Delete(id uint) error {
	return s.repo.Delete(id)
}
