package service

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/oziev02/EventBooker/internal/models"
	"github.com/oziev02/EventBooker/internal/repository"
	"gorm.io/gorm"
)

type BookingService interface {
	CreateBooking(eventID, userID uuid.UUID, seats int) (*models.Booking, error)
	ConfirmBooking(bookingID uuid.UUID) (*models.Booking, error)
	GetBooking(id uuid.UUID) (*models.Booking, error)
	GetBookingsByEvent(eventID uuid.UUID) ([]models.Booking, error)
	GetBookingsByUser(userID uuid.UUID) ([]models.Booking, error)
	CancelExpiredBookings() (int, error)
}

type bookingService struct {
	bookingRepo repository.BookingRepository
	eventRepo   repository.EventRepository
	db          *gorm.DB
}

func NewBookingService(bookingRepo repository.BookingRepository, eventRepo repository.EventRepository, db *gorm.DB) BookingService {
	return &bookingService{
		bookingRepo: bookingRepo,
		eventRepo:   eventRepo,
		db:          db,
	}
}

func (s *bookingService) CreateBooking(eventID, userID uuid.UUID, seats int) (*models.Booking, error) {
	if seats <= 0 {
		return nil, errors.New("seats must be greater than 0")
	}

	// Start transaction
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Get event with lock
	var event models.Event
	if err := tx.Set("gorm:query_option", "FOR UPDATE").Where("id = ?", eventID).First(&event).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrEventNotFound
		}
		return nil, err
	}

	// Calculate available seats
	var bookedSeats int64
	if err := tx.Model(&models.Booking{}).
		Where("event_id = ? AND status IN ?", eventID, []models.BookingStatus{models.BookingStatusPending, models.BookingStatusConfirmed}).
		Select("COALESCE(SUM(seats), 0)").
		Scan(&bookedSeats).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	availableSeats := event.TotalSeats - int(bookedSeats)
	if availableSeats < seats {
		tx.Rollback()
		return nil, repository.ErrNotEnoughSeats
	}

	// Create booking
	expirationMinutes := event.BookingExpiration
	if expirationMinutes <= 0 {
		expirationMinutes = 30 // default
	}

	booking := &models.Booking{
		EventID:   eventID,
		UserID:    userID,
		Status:    models.BookingStatusPending,
		Seats:     seats,
		ExpiresAt: time.Now().Add(time.Duration(expirationMinutes) * time.Minute),
	}

	if err := tx.Create(booking).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return booking, nil
}

func (s *bookingService) ConfirmBooking(bookingID uuid.UUID) (*models.Booking, error) {
	booking, err := s.bookingRepo.GetByID(bookingID)
	if err != nil {
		return nil, err
	}

	if booking.Status != models.BookingStatusPending {
		return nil, errors.New("booking is not in pending status")
	}

	if booking.IsExpired() {
		booking.Status = models.BookingStatusExpired
		if err := s.bookingRepo.Update(booking); err != nil {
			return nil, err
		}
		return nil, errors.New("booking has expired")
	}

	booking.Status = models.BookingStatusConfirmed
	if err := s.bookingRepo.Update(booking); err != nil {
		return nil, err
	}

	return booking, nil
}

func (s *bookingService) GetBooking(id uuid.UUID) (*models.Booking, error) {
	return s.bookingRepo.GetByID(id)
}

func (s *bookingService) GetBookingsByEvent(eventID uuid.UUID) ([]models.Booking, error) {
	return s.bookingRepo.GetByEventID(eventID)
}

func (s *bookingService) GetBookingsByUser(userID uuid.UUID) ([]models.Booking, error) {
	return s.bookingRepo.GetByUserID(userID)
}

func (s *bookingService) CancelExpiredBookings() (int, error) {
	expiredBookings, err := s.bookingRepo.GetExpiredPending()
	if err != nil {
		return 0, err
	}

	count := 0
	for _, booking := range expiredBookings {
		booking.Status = models.BookingStatusCancelled
		if err := s.bookingRepo.Update(&booking); err != nil {
			continue
		}
		count++
	}

	return count, nil
}

