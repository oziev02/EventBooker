package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Event struct {
	ID                uuid.UUID `gorm:"type:uuid;primary_key" json:"id"`
	Title             string    `gorm:"not null" json:"title"`
	Description       string    `json:"description"`
	Date              time.Time `gorm:"not null" json:"date"`
	TotalSeats        int       `gorm:"not null" json:"total_seats"`
	AvailableSeats    int       `gorm:"not null;default:0" json:"available_seats"`
	RequiresPayment   bool      `gorm:"default:true" json:"requires_payment"`
	BookingExpiration int       `gorm:"not null;default:30" json:"booking_expiration"` // minutes
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`

	Bookings []Booking `gorm:"foreignKey:EventID" json:"bookings,omitempty"`
}

func (e *Event) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	if e.AvailableSeats == 0 {
		e.AvailableSeats = e.TotalSeats
	}
	return nil
}

