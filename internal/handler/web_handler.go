package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/oziev02/EventBooker/internal/models"
	"github.com/oziev02/EventBooker/internal/service"
	"go.uber.org/zap"
)

type WebHandler struct {
	eventService   service.EventService
	bookingService service.BookingService
	userService    service.UserService
	logger         *zap.Logger
}

func NewWebHandler(eventService service.EventService, bookingService service.BookingService, userService service.UserService, logger *zap.Logger) *WebHandler {
	return &WebHandler{
		eventService:   eventService,
		bookingService: bookingService,
		userService:    userService,
		logger:         logger,
	}
}

func (h *WebHandler) Index(c *gin.Context) {
	session := sessions.Default(c)
	userIDStr := session.Get("user_id")
	
	var userID uuid.UUID
	if userIDStr != nil {
		userID, _ = uuid.Parse(userIDStr.(string))
	}

	events, err := h.eventService.GetAllEvents()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"error": err.Error()})
		return
	}

	var userBookings []models.Booking
	if userID != uuid.Nil {
		bookings, _ := h.bookingService.GetBookingsByUser(userID)
		userBookings = bookings
	}

	c.HTML(http.StatusOK, "index.html", gin.H{
		"events":        events,
		"user_id":       userIDStr,
		"user_name":     session.Get("user_name"),
		"user_role":     session.Get("user_role"),
		"user_bookings": userBookings,
	})
}

func (h *WebHandler) AdminPanel(c *gin.Context) {
	if h.logger != nil {
		h.logger.Info("AdminPanel handler called")
	}
	
	session := sessions.Default(c)
	events, err := h.eventService.GetAllEvents()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error":    "Ошибка при загрузке мероприятий: " + err.Error(),
			"user_id":   session.Get("user_id"),
			"user_name": session.Get("user_name"),
			"user_role": session.Get("user_role"),
		})
		return
	}

	users, err := h.userService.GetAllUsers()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error":    "Ошибка при загрузке пользователей: " + err.Error(),
			"user_id":   session.Get("user_id"),
			"user_name": session.Get("user_name"),
			"user_role": session.Get("user_role"),
		})
		return
	}

	// Ensure events and users are not nil
	if events == nil {
		events = []models.Event{}
	}
	if users == nil {
		users = []models.User{}
	}

	// Prepare template data
	data := gin.H{
		"events":    events,
		"users":     users,
		"user_id":   session.Get("user_id"),
		"user_name": session.Get("user_name"),
		"user_role": session.Get("user_role"),
	}

	// Log data for debugging
	if h.logger != nil {
		h.logger.Info("Rendering admin panel",
			zap.Int("events_count", len(events)),
			zap.Int("users_count", len(users)),
		)
	}

	// Render admin panel template
	c.HTML(http.StatusOK, "admin.html", data)
}

func (h *WebHandler) CreateEventForm(c *gin.Context) {
	c.HTML(http.StatusOK, "create_event.html", gin.H{})
}

func (h *WebHandler) CreateEvent(c *gin.Context) {
	title := c.PostForm("title")
	description := c.PostForm("description")
	dateStr := c.PostForm("date")
	totalSeatsStr := c.PostForm("total_seats")
	totalSeats, _ := strconv.Atoi(totalSeatsStr)
	requiresPayment := c.PostForm("requires_payment") == "on"
	
	var expirationMinutes int
	if expStr := c.PostForm("booking_expiration"); expStr != "" {
		expirationMinutes, _ = strconv.Atoi(expStr)
	}

	date, err := time.Parse("2006-01-02T15:04", dateStr)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{"error": "invalid date format"})
		return
	}

	_, err = h.eventService.CreateEvent(title, description, date, totalSeats, requiresPayment, expirationMinutes)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{"error": err.Error()})
		return
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}

func (h *WebHandler) BookEvent(c *gin.Context) {
	eventIDStr := c.Param("id")
	eventID, err := uuid.Parse(eventIDStr)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{"error": "invalid event ID"})
		return
	}

	userID, err := GetUserID(c)
	if err != nil || userID == uuid.Nil {
		c.Redirect(http.StatusSeeOther, "/login")
		return
	}

	seatsStr := c.PostForm("seats")
	seats, _ := strconv.Atoi(seatsStr)
	if seats <= 0 {
		seats = 1
	}

	_, err = h.bookingService.CreateBooking(eventID, userID, seats)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{"error": err.Error()})
		return
	}

	c.Redirect(http.StatusSeeOther, "/")
}

func (h *WebHandler) ConfirmBooking(c *gin.Context) {
	bookingIDStr := c.PostForm("booking_id")
	if bookingIDStr == "" {
		bookingIDStr = c.Query("booking_id")
	}
	if bookingIDStr == "" {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{"error": "booking_id is required"})
		return
	}

	bookingID, err := uuid.Parse(bookingIDStr)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{"error": "invalid booking ID"})
		return
	}

	_, err = h.bookingService.ConfirmBooking(bookingID)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", gin.H{"error": err.Error()})
		return
	}

	c.Redirect(http.StatusSeeOther, "/")
}

func (h *WebHandler) LoginPage(c *gin.Context) {
	session := sessions.Default(c)
	data := gin.H{
		"user_id":   session.Get("user_id"),
		"user_name": session.Get("user_name"),
		"user_role": session.Get("user_role"),
	}
	c.HTML(http.StatusOK, "login.html", data)
}

func (h *WebHandler) RegisterPage(c *gin.Context) {
	session := sessions.Default(c)
	c.HTML(http.StatusOK, "register.html", gin.H{
		"user_id":   session.Get("user_id"),
		"user_name": session.Get("user_name"),
		"user_role": session.Get("user_role"),
	})
}

