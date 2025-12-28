package repository

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/oziev02/EventBooker/internal/models"
	"gorm.io/gorm"
)

var (
	ErrBookingNotFound = errors.New("booking not found")
)

type BookingRepository interface {
	Create(booking *models.Booking) error
	GetByID(id uuid.UUID) (*models.Booking, error)
	GetByEventID(eventID uuid.UUID) ([]models.Booking, error)
	GetByUserID(userID uuid.UUID) ([]models.Booking, error)
	GetExpiredPending() ([]models.Booking, error)
	Update(booking *models.Booking) error
	Delete(id uuid.UUID) error
	CountPendingByEvent(eventID uuid.UUID) (int, error)
}

type bookingRepository struct {
	db *gorm.DB
}

func NewBookingRepository(db *gorm.DB) BookingRepository {
	return &bookingRepository{db: db}
}

func (r *bookingRepository) Create(booking *models.Booking) error {
	return r.db.Create(booking).Error
}

func (r *bookingRepository) GetByID(id uuid.UUID) (*models.Booking, error) {
	var booking models.Booking
	if err := r.db.Preload("Event").Preload("User").
		Where("id = ?", id).First(&booking).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBookingNotFound
		}
		return nil, err
	}
	return &booking, nil
}

func (r *bookingRepository) GetByEventID(eventID uuid.UUID) ([]models.Booking, error) {
	var bookings []models.Booking
	if err := r.db.Preload("User").
		Where("event_id = ? AND status != ?", eventID, models.BookingStatusCancelled).
		Find(&bookings).Error; err != nil {
		return nil, err
	}
	return bookings, nil
}

func (r *bookingRepository) GetByUserID(userID uuid.UUID) ([]models.Booking, error) {
	var bookings []models.Booking
	if err := r.db.Preload("Event").
		Where("user_id = ? AND status != ?", userID, models.BookingStatusCancelled).
		Find(&bookings).Error; err != nil {
		return nil, err
	}
	return bookings, nil
}

func (r *bookingRepository) GetExpiredPending() ([]models.Booking, error) {
	var bookings []models.Booking
	now := time.Now()
	if err := r.db.Preload("Event").Preload("User").
		Where("status = ? AND expires_at < ?", models.BookingStatusPending, now).
		Find(&bookings).Error; err != nil {
		return nil, err
	}
	return bookings, nil
}

func (r *bookingRepository) Update(booking *models.Booking) error {
	return r.db.Save(booking).Error
}

func (r *bookingRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Booking{}, id).Error
}

func (r *bookingRepository) CountPendingByEvent(eventID uuid.UUID) (int, error) {
	var count int64
	if err := r.db.Model(&models.Booking{}).
		Where("event_id = ? AND status = ?", eventID, models.BookingStatusPending).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}

