package main

import (
	"context"
	"html/template"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/oziev02/EventBooker/internal/config"
	"github.com/oziev02/EventBooker/internal/handler"
	"github.com/oziev02/EventBooker/internal/middleware"
	"github.com/oziev02/EventBooker/internal/models"
	"github.com/oziev02/EventBooker/internal/repository"
	"github.com/oziev02/EventBooker/internal/service"
	"github.com/oziev02/EventBooker/internal/worker"
	"github.com/oziev02/EventBooker/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	// Initialize logger
	if err := logger.Init(cfg.Logging.Level); err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}
	defer logger.Sync()

	log := logger.Get()
	log.Info("Starting EventBooker application", zap.String("version", "1.0.0"))

	// Initialize database
	db, err := initDB(cfg, log)
	if err != nil {
		log.Fatal("Failed to connect to database", zap.Error(err))
	}

	// Auto-migrate
	if err := migrateDB(db, log); err != nil {
		log.Fatal("Failed to migrate database", zap.Error(err))
	}

	// Initialize repositories
	eventRepo := repository.NewEventRepository(db)
	bookingRepo := repository.NewBookingRepository(db)
	userRepo := repository.NewUserRepository(db)

	// Initialize services
	bookingConfig := &service.BookingConfig{
		DefaultExpirationMinutes: cfg.Booking.DefaultExpirationMinutes,
	}
	eventService := service.NewEventService(eventRepo, bookingRepo, bookingConfig)
	bookingService := service.NewBookingService(bookingRepo, eventRepo, db)
	userService := service.NewUserService(userRepo)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(userService)
	eventHandler := handler.NewEventHandler(eventService)
	bookingHandler := handler.NewBookingHandler(bookingService)
	webHandler := handler.NewWebHandler(eventService, bookingService, userService, log)

	// Initialize worker
	bookingCleaner := worker.NewBookingCleaner(bookingService, cfg.Booking.CleanupIntervalMinutes)
	bookingCleaner.SetLogger(log)
	go bookingCleaner.Start()
	defer bookingCleaner.Stop()

	// Create default admin user if not exists
	createDefaultAdmin(userService, log)

	// Setup router
	router := setupRouter(cfg, authHandler, eventHandler, bookingHandler, webHandler, log)

	// Create HTTP server with timeouts
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Start server in a goroutine
	go func() {
		log.Info("Server starting", zap.String("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server forced to shutdown", zap.Error(err))
	}

	log.Info("Server exited")
}

func initDB(cfg *config.Config, log *zap.Logger) (*gorm.DB, error) {
	var db *gorm.DB
	var err error

	if cfg.Database.Driver == "postgres" {
		dsn := cfg.GetDSN()
		log.Info("Connecting to PostgreSQL database", zap.String("host", cfg.Database.Host), zap.String("db", cfg.Database.DBName))
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			PrepareStmt: false, // Disable prepared statements to avoid argument issues
		})
	} else {
		log.Info("Using SQLite database", zap.String("file", "storage/db/eventbooker.db"))
		// Create storage/db directory if it doesn't exist
		if err := os.MkdirAll("storage/db", 0755); err != nil {
			return nil, err
		}
		db, err = gorm.Open(sqlite.Open("storage/db/eventbooker.db"), &gorm.Config{})
	}

	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Test connection
	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}

	log.Info("Database connection established successfully")
	return db, nil
}

func migrateDB(db *gorm.DB, log *zap.Logger) error {
	log.Info("Running database migrations...")
	
	// Migrate models one by one to identify any issues
	if err := db.AutoMigrate(&models.User{}); err != nil {
		log.Error("Failed to migrate User model", zap.Error(err))
		return err
	}
	log.Info("User model migrated successfully")
	
	if err := db.AutoMigrate(&models.Event{}); err != nil {
		log.Error("Failed to migrate Event model", zap.Error(err))
		return err
	}
	log.Info("Event model migrated successfully")
	
	if err := db.AutoMigrate(&models.Booking{}); err != nil {
		log.Error("Failed to migrate Booking model", zap.Error(err))
		return err
	}
	log.Info("Booking model migrated successfully")
	
	log.Info("Database migrations completed successfully")
	return nil
}

func setupRouter(
	cfg *config.Config,
	authHandler *handler.AuthHandler,
	eventHandler *handler.EventHandler,
	bookingHandler *handler.BookingHandler,
	webHandler *handler.WebHandler,
	log *zap.Logger,
) *gin.Engine {
	// Set Gin mode based on environment
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Add middleware - Recovery must be first
	router.Use(middleware.RecoveryMiddleware(log))
	router.Use(middleware.LoggerMiddleware(log))
	
	// Custom error handler for template rendering
	router.Use(func(c *gin.Context) {
		c.Next()
		// Check if there was an error during rendering
		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				log.Error("Request error", zap.Error(err))
			}
		}
	})

	// Session middleware
	store := cookie.NewStore([]byte(cfg.Session.Secret))
	router.Use(sessions.Sessions("eventbooker", store))

	// Load HTML templates with custom functions
	router.SetFuncMap(template.FuncMap{
		"formatTime": func(t interface{}) string {
			if t == nil {
				return "-"
			}
			switch v := t.(type) {
			case time.Time:
				if v.IsZero() {
					return "-"
				}
				return v.Format("02.01.2006 15:04")
			default:
				return "-"
			}
		},
	})
	// Load templates in specific order
	// Note: Blocks with the same name (title, content) from later templates override earlier ones
	// This is a limitation of Go's template system when using shared blocks
	router.LoadHTMLFiles(
		"web/templates/base.html",
		"web/templates/index.html",
		"web/templates/admin.html",
		"web/templates/admin_test.html",
		"web/templates/create_event.html",
		"web/templates/error.html",
		"web/templates/login.html",
		"web/templates/register.html",
	)

	// Static files
	router.Static("/static", "./web/static")

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"service": "eventbooker",
		})
	})

	// Test endpoint for admin panel without middleware
	router.GET("/admin/debug", func(c *gin.Context) {
		c.HTML(http.StatusOK, "admin.html", gin.H{
			"events":    []models.Event{},
			"users":     []models.User{},
			"user_id":   "debug",
			"user_name": "Debug",
			"user_role": "admin",
		})
	})

	// Test endpoint for admin panel
	router.GET("/admin/test", handler.RequireAuth(), handler.RequireAdmin(), func(c *gin.Context) {
		c.HTML(http.StatusOK, "admin.html", gin.H{
			"events":    []models.Event{},
			"users":     []models.User{},
			"user_id":   "test",
			"user_name": "Test",
			"user_role": "admin",
		})
	})

	// Web routes
	router.GET("/", webHandler.Index)
	router.GET("/login", webHandler.LoginPage)
	router.POST("/login", authHandler.Login)
	router.GET("/register", webHandler.RegisterPage)
	router.POST("/register", authHandler.Register)
	router.GET("/logout", authHandler.Logout)
	router.GET("/admin", handler.RequireAuth(), handler.RequireAdmin(), webHandler.AdminPanel)
	router.GET("/admin/events/create", handler.RequireAuth(), handler.RequireAdmin(), webHandler.CreateEventForm)
	router.POST("/admin/events/create", handler.RequireAuth(), handler.RequireAdmin(), webHandler.CreateEvent)
	router.POST("/events/:id/book", handler.RequireAuth(), webHandler.BookEvent)
	router.POST("/events/:id/confirm", handler.RequireAuth(), webHandler.ConfirmBooking)

	// API routes
	api := router.Group("/api/v1")
	{
		api.POST("/events", handler.RequireAuth(), handler.RequireAdmin(), eventHandler.CreateEvent)
		api.GET("/events", eventHandler.GetAllEvents)
		api.GET("/events/:id", eventHandler.GetEvent)
		api.POST("/events/:id/book", handler.RequireAuth(), bookingHandler.BookEvent)
		api.POST("/events/:id/confirm", handler.RequireAuth(), bookingHandler.ConfirmBooking)
	}

	return router
}

func createDefaultAdmin(userService service.UserService, log *zap.Logger) {
	_, err := userService.GetUserByEmail("admin@eventbooker.com")
	if err != nil {
		_, err := userService.CreateUser(
			"admin@eventbooker.com",
			"Admin",
			"admin123",
			models.UserRoleAdmin,
		)
		if err != nil {
			log.Error("Failed to create default admin", zap.Error(err))
		} else {
			log.Info("Default admin created", zap.String("email", "admin@eventbooker.com"), zap.String("password", "admin123"))
		}
	}
}

