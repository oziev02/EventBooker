package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusConfirmed BookingStatus = "confirmed"
	BookingStatusCancelled BookingStatus = "cancelled"
	BookingStatusExpired   BookingStatus = "expired"
)

type Booking struct {
	ID        uuid.UUID    `gorm:"type:uuid;primary_key" json:"id"`
	EventID   uuid.UUID    `gorm:"type:uuid;not null;index" json:"event_id"`
	UserID    uuid.UUID    `gorm:"type:uuid;not null;index" json:"user_id"`
	Status    BookingStatus `gorm:"type:varchar(20);not null;default:'pending';index" json:"status"`
	Seats     int          `gorm:"not null" json:"seats"`
	CreatedAt time.Time    `gorm:"not null;index" json:"created_at"`
	ExpiresAt time.Time    `gorm:"not null;index" json:"expires_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Event Event `gorm:"foreignKey:EventID" json:"event,omitempty"`
	User  User  `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (b *Booking) BeforeCreate(tx *gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return nil
}

func (b *Booking) IsExpired() bool {
	return time.Now().After(b.ExpiresAt) && b.Status == BookingStatusPending
}

