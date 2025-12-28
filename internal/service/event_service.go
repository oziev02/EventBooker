package service

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/oziev02/EventBooker/internal/models"
	"github.com/oziev02/EventBooker/internal/repository"
)

type EventService interface {
	CreateEvent(title, description string, date time.Time, totalSeats int, requiresPayment bool, expirationMinutes int) (*models.Event, error)
	GetEvent(id uuid.UUID) (*models.Event, error)
	GetAllEvents() ([]models.Event, error)
	UpdateEvent(id uuid.UUID, title, description string, date time.Time, totalSeats int) (*models.Event, error)
	DeleteEvent(id uuid.UUID) error
}

type eventService struct {
	eventRepo   repository.EventRepository
	bookingRepo repository.BookingRepository
	config      *BookingConfig
}

type BookingConfig struct {
	DefaultExpirationMinutes int
}

func NewEventService(eventRepo repository.EventRepository, bookingRepo repository.BookingRepository, config *BookingConfig) EventService {
	return &eventService{
		eventRepo:   eventRepo,
		bookingRepo: bookingRepo,
		config:      config,
	}
}

func (s *eventService) CreateEvent(title, description string, date time.Time, totalSeats int, requiresPayment bool, expirationMinutes int) (*models.Event, error) {
	if totalSeats <= 0 {
		return nil, errors.New("total seats must be greater than 0")
	}

	if expirationMinutes <= 0 {
		expirationMinutes = s.config.DefaultExpirationMinutes
	}

	event := &models.Event{
		Title:             title,
		Description:       description,
		Date:              date,
		TotalSeats:        totalSeats,
		AvailableSeats:    totalSeats,
		RequiresPayment:   requiresPayment,
		BookingExpiration: expirationMinutes,
	}

	if err := s.eventRepo.Create(event); err != nil {
		return nil, err
	}

	return event, nil
}

func (s *eventService) GetEvent(id uuid.UUID) (*models.Event, error) {
	event, err := s.eventRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Calculate available seats
	bookings, err := s.bookingRepo.GetByEventID(id)
	if err != nil {
		return nil, err
	}

	bookedSeats := 0
	for _, booking := range bookings {
		if booking.Status == models.BookingStatusPending || booking.Status == models.BookingStatusConfirmed {
			bookedSeats += booking.Seats
		}
	}

	event.AvailableSeats = event.TotalSeats - bookedSeats
	return event, nil
}

func (s *eventService) GetAllEvents() ([]models.Event, error) {
	events, err := s.eventRepo.GetAll()
	if err != nil {
		return nil, err
	}

	// Calculate available seats for each event
	for i := range events {
		bookings, err := s.bookingRepo.GetByEventID(events[i].ID)
		if err != nil {
			continue
		}

		bookedSeats := 0
		for _, booking := range bookings {
			if booking.Status == models.BookingStatusPending || booking.Status == models.BookingStatusConfirmed {
				bookedSeats += booking.Seats
			}
		}

		events[i].AvailableSeats = events[i].TotalSeats - bookedSeats
	}

	return events, nil
}

func (s *eventService) UpdateEvent(id uuid.UUID, title, description string, date time.Time, totalSeats int) (*models.Event, error) {
	event, err := s.eventRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	event.Title = title
	event.Description = description
	event.Date = date
	event.TotalSeats = totalSeats

	if err := s.eventRepo.Update(event); err != nil {
		return nil, err
	}

	return event, nil
}

func (s *eventService) DeleteEvent(id uuid.UUID) error {
	return s.eventRepo.Delete(id)
}

