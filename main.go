package main

import (
	"inventory-management-system/internal/config"
	"inventory-management-system/internal/database"
	"inventory-management-system/internal/handlers"
	"inventory-management-system/internal/middleware"
	"inventory-management-system/internal/models"
	"inventory-management-system/internal/services"
	"log"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.Initialize(cfg.Database)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Auto-migrate models
	if err := models.AutoMigrate(db); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Initialize services
	authService := services.NewAuthService(cfg.Auth)
	rbacService := services.NewRBACService(db)
	inventoryService := services.NewInventoryService(db)
	notificationService := services.NewNotificationService(cfg.Email, db)
	fileService := services.NewFileService(cfg.S3)

	// Initialize Echo
	e := echo.New()

	// Middleware
	e.Use(echoMiddleware.Logger())
	e.Use(echoMiddleware.Recover())
	e.Use(middleware.CORS())
	e.Use(middleware.NewRateLimiterMemoryStore(20).RateLimiter())
	e.Use(middleware.DatabaseMiddleware(db))

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, rbacService)
	inventoryHandler := handlers.NewInventoryHandler(inventoryService, rbacService)
	notificationHandler := handlers.NewNotificationHandler(notificationService)
	fileHandler := handlers.NewFileHandler(fileService)

	// Routes
	api := e.Group("/api/v1")

	// Auth routes
	auth := api.Group("/auth")
	auth.POST("/login", authHandler.Login)
	auth.POST("/register", authHandler.Register)
	auth.POST("/refresh", authHandler.RefreshToken)
	auth.POST("/logout", authHandler.Logout)

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.JWTWithConfig(middleware.JWTConfig{
		AuthConfig: cfg.Auth,
	}))

	// Inventory routes
	inventory := protected.Group("/inventory")
	inventory.GET("", inventoryHandler.GetItems)
	inventory.POST("", inventoryHandler.CreateItem)
	inventory.GET("/:id", inventoryHandler.GetItem)
	inventory.PUT("/:id", inventoryHandler.UpdateItem)
	inventory.DELETE("/:id", inventoryHandler.DeleteItem)
	inventory.POST("/:id/stock", inventoryHandler.UpdateStock)
	inventory.GET("/:id/audit", inventoryHandler.GetAuditLog)

	// File upload routes
	files := protected.Group("/files")
	files.POST("/upload", fileHandler.UploadFile)
	files.DELETE("/:id", fileHandler.DeleteFile)

	// Notification routes
	notifications := protected.Group("/notifications")
	notifications.GET("", notificationHandler.GetNotifications)
	notifications.POST("/send", notificationHandler.SendNotification)

	// Start server
	log.Printf("Server starting on port %s", cfg.Server.Port)
	if err := e.Start(":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
