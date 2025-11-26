package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/iot-monitoring/backend/internal/config"
	"github.com/iot-monitoring/backend/internal/database"
	"github.com/iot-monitoring/backend/internal/handlers"
	"github.com/iot-monitoring/backend/internal/middleware"
	"github.com/iot-monitoring/backend/internal/repository"
	"github.com/iot-monitoring/backend/internal/websocket"
)

func main() {
	// Load configuration
	cfg := config.Load()
	log.Println("Configuration loaded")

	// Initialize database
	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("Database connected")

	// Initialize repository
	repo := repository.New(db)

	// Initialize WebSocket hub
	wsHub := websocket.NewHub()
	go wsHub.Run()
	log.Println("WebSocket hub started")

	// Initialize handlers
	handler := handlers.New(repo, cfg, wsHub)

	// Setup Gin router
	if cfg.LogLevel != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.Default()

	// CORS middleware
	router.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// ============================================
	// Public Routes
	// ============================================
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": "IoT Backend API",
			"version": "1.0.0",
			"status":  "running",
		})
	})

	router.GET("/health", handler.HealthCheck)
	router.POST("/auth/login", handler.Login)

	// ============================================
	// API Routes (with optional auth)
	// ============================================
	api := router.Group("/api")
	api.Use(middleware.OptionalAuthMiddleware(cfg.JWTSecret))
	{
		// Device endpoints
		api.GET("/devices", handler.GetAllDevices)
		api.GET("/devices/:id", handler.GetDeviceByID)
		api.GET("/devices/:id/latest", handler.GetLatestReading)
		api.GET("/devices/:id/logs", handler.GetSensorLogs)
		api.GET("/devices/:id/hourly", handler.GetHourlyAggregates)
		api.GET("/devices/:id/daily", handler.GetDailyAggregates)

		// Alert endpoints
		api.GET("/alerts", handler.GetRecentAlerts)

		// Stats endpoint
		api.GET("/stats", handler.GetStats)
	}

	// ============================================
	// WebSocket Routes
	// ============================================
	router.GET("/ws", handler.WebSocketHandler)

	// ============================================
	// Protected Routes (require auth)
	// ============================================
	// protected := router.Group("/api/admin")
	// protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	// {
	// 	// Add admin-only endpoints here
	// }

	// ============================================
	// Start Server
	// ============================================
	addr := cfg.ServerHost + ":" + cfg.ServerPort
	srv := &http.Server{
		Addr:           addr,
		Handler:        router,
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   15 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Starting server on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
