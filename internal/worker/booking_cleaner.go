package worker

import (
	"time"

	"github.com/oziev02/EventBooker/internal/service"
	"go.uber.org/zap"
)

type BookingCleaner struct {
	bookingService service.BookingService
	interval       time.Duration
	stopChan       chan struct{}
	logger         *zap.Logger
}

func NewBookingCleaner(bookingService service.BookingService, intervalMinutes int) *BookingCleaner {
	return &BookingCleaner{
		bookingService: bookingService,
		interval:       time.Duration(intervalMinutes) * time.Minute,
		stopChan:       make(chan struct{}),
		logger:         nil, // Will be set via SetLogger
	}
}

func (bc *BookingCleaner) SetLogger(logger *zap.Logger) {
	bc.logger = logger
}

func (bc *BookingCleaner) Start() {
	ticker := time.NewTicker(bc.interval)
	defer ticker.Stop()

	if bc.logger != nil {
		bc.logger.Info("Booking cleaner started", zap.Duration("interval", bc.interval))
	}

	// Run immediately on start
	bc.cleanExpiredBookings()

	for {
		select {
		case <-ticker.C:
			bc.cleanExpiredBookings()
		case <-bc.stopChan:
			if bc.logger != nil {
				bc.logger.Info("Booking cleaner stopped")
			}
			return
		}
	}
}

func (bc *BookingCleaner) Stop() {
	close(bc.stopChan)
}

func (bc *BookingCleaner) cleanExpiredBookings() {
	count, err := bc.bookingService.CancelExpiredBookings()
	if err != nil {
		if bc.logger != nil {
			bc.logger.Error("Error cleaning expired bookings", zap.Error(err))
		}
		return
	}
	if count > 0 && bc.logger != nil {
		bc.logger.Info("Cancelled expired bookings", zap.Int("count", count))
	}
}

