package handlers

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/iot-monitoring/backend/internal/auth"
	"github.com/iot-monitoring/backend/internal/config"
	"github.com/iot-monitoring/backend/internal/models"
	"github.com/iot-monitoring/backend/internal/repository"
	ws "github.com/iot-monitoring/backend/internal/websocket"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	repo   *repository.Repository
	config *config.Config
	wsHub  *ws.Hub
}

// New creates a new handler
func New(repo *repository.Repository, cfg *config.Config, wsHub *ws.Hub) *Handler {
	return &Handler{
		repo:   repo,
		config: cfg,
		wsHub:  wsHub,
	}
}

// ============================================
// Health Check
// ============================================

// HealthCheck handles health check requests
func (h *Handler) HealthCheck(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Check database health
	dbHealthy := true
	if err := h.repo.Health(ctx); err != nil {
		dbHealthy = false
	}

	status := "healthy"
	if !dbHealthy {
		status = "degraded"
	}

	c.JSON(http.StatusOK, models.HealthCheck{
		Status:            status,
		Service:           "iot-backend-api",
		Timestamp:         time.Now(),
		DatabaseConnected: dbHealthy,
	})
}

// ============================================
// Device Endpoints
// ============================================

// GetAllDevices retrieves all devices
func (h *Handler) GetAllDevices(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	devices, err := h.repo.GetAllDevices(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve devices"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"devices": devices,
		"count":   len(devices),
	})
}

// GetDeviceByID retrieves a device by ID
func (h *Handler) GetDeviceByID(c *gin.Context) {
	deviceIDStr := c.Param("id")
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Try to parse as UUID first
	deviceUUID, err := uuid.Parse(deviceIDStr)
	var device *models.Device
	
	if err == nil {
		device, err = h.repo.GetDeviceByID(ctx, deviceUUID)
	} else {
		// If not UUID, try as device_id string
		device, err = h.repo.GetDeviceByDeviceID(ctx, deviceIDStr)
	}

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
		return
	}

	c.JSON(http.StatusOK, device)
}

// GetLatestReading retrieves the latest sensor reading for a device
func (h *Handler) GetLatestReading(c *gin.Context) {
	deviceIDStr := c.Param("id")
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Get device first
	deviceUUID, err := uuid.Parse(deviceIDStr)
	var device *models.Device
	
	if err == nil {
		device, err = h.repo.GetDeviceByID(ctx, deviceUUID)
	} else {
		device, err = h.repo.GetDeviceByDeviceID(ctx, deviceIDStr)
	}

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
		return
	}

	// Get latest sensor log
	sensorLog, err := h.repo.GetLatestSensorLog(ctx, device.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "No sensor data found"})
		return
	}

	c.JSON(http.StatusOK, sensorLog)
}

// GetSensorLogs retrieves sensor logs with pagination and time range
func (h *Handler) GetSensorLogs(c *gin.Context) {
	deviceIDStr := c.Param("id")
	
	// Parse query parameters
	limitStr := c.DefaultQuery("limit", "100")
	offsetStr := c.DefaultQuery("offset", "0")
	startTimeStr := c.Query("start_time")
	endTimeStr := c.Query("end_time")

	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)

	// Default time range: last 24 hours
	endTime := time.Now()
	startTime := endTime.Add(-24 * time.Hour)

	if startTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			startTime = t
		}
	}
	if endTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			endTime = t
		}
	}

	// Limit max results
	if limit > 1000 {
		limit = 1000
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get device
	deviceUUID, err := uuid.Parse(deviceIDStr)
	var device *models.Device
	
	if err == nil {
		device, err = h.repo.GetDeviceByID(ctx, deviceUUID)
	} else {
		device, err = h.repo.GetDeviceByDeviceID(ctx, deviceIDStr)
	}

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
		return
	}

	// Get sensor logs
	logs, err := h.repo.GetSensorLogs(ctx, device.ID, startTime, endTime, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve sensor logs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"device_id":  device.DeviceID,
		"logs":       logs,
		"count":      len(logs),
		"start_time": startTime,
		"end_time":   endTime,
		"limit":      limit,
		"offset":     offset,
	})
}

// GetHourlyAggregates retrieves hourly aggregated data
func (h *Handler) GetHourlyAggregates(c *gin.Context) {
	deviceIDStr := c.Param("id")
	
	// Parse time range (default: last 7 days)
	endTime := time.Now()
	startTime := endTime.Add(-7 * 24 * time.Hour)

	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			startTime = t
		}
	}
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			endTime = t
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get device
	deviceUUID, err := uuid.Parse(deviceIDStr)
	var device *models.Device
	
	if err == nil {
		device, err = h.repo.GetDeviceByID(ctx, deviceUUID)
	} else {
		device, err = h.repo.GetDeviceByDeviceID(ctx, deviceIDStr)
	}

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
		return
	}

	// Get aggregates
	aggregates, err := h.repo.GetHourlyAggregates(ctx, device.ID, startTime, endTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve aggregates"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"device_id":  device.DeviceID,
		"aggregates": aggregates,
		"count":      len(aggregates),
		"start_time": startTime,
		"end_time":   endTime,
	})
}

// GetDailyAggregates retrieves daily aggregated data
func (h *Handler) GetDailyAggregates(c *gin.Context) {
	deviceIDStr := c.Param("id")
	
	// Parse time range (default: last 30 days)
	endTime := time.Now()
	startTime := endTime.Add(-30 * 24 * time.Hour)

	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			startTime = t
		}
	}
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			endTime = t
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get device
	deviceUUID, err := uuid.Parse(deviceIDStr)
	var device *models.Device
	
	if err == nil {
		device, err = h.repo.GetDeviceByID(ctx, deviceUUID)
	} else {
		device, err = h.repo.GetDeviceByDeviceID(ctx, deviceIDStr)
	}

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
		return
	}

	// Get aggregates
	aggregates, err := h.repo.GetDailyAggregates(ctx, device.ID, startTime, endTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve aggregates"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"device_id":  device.DeviceID,
		"aggregates": aggregates,
		"count":      len(aggregates),
		"start_time": startTime,
		"end_time":   endTime,
	})
}

// ============================================
// Authentication
// ============================================

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token     string       `json:"token"`
	User      *models.User `json:"user"`
	ExpiresAt time.Time    `json:"expires_at"`
}

// Login handles user authentication
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Get user from database
	user, err := h.repo.GetUserByUsername(ctx, req.Username)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Check password
	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Check if user is active
	if !user.IsActive {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Account is disabled"})
		return
	}

	// Generate JWT token
	token, err := auth.GenerateToken(
		user.ID,
		user.Username,
		user.Role,
		h.config.JWTSecret,
		h.config.JWTExpirationHours,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, LoginResponse{
		Token:     token,
		User:      user,
		ExpiresAt: time.Now().Add(time.Duration(h.config.JWTExpirationHours) * time.Hour),
	})
}

// ============================================
// WebSocket
// ============================================

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Configure appropriately for production
	},
}

// WebSocketHandler handles WebSocket connections
func (h *Handler) WebSocketHandler(c *gin.Context) {
	deviceID := c.Query("device_id")

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to upgrade connection"})
		return
	}

	client := &ws.Client{
		ID:       uuid.New().String(),
		Conn:     conn,
		Send:     make(chan []byte, 256),
		DeviceID: deviceID,
	}

	h.wsHub.Register(client)

	// Start read and write pumps
	go client.WritePump()
	go client.ReadPump(h.wsHub)
}

// ============================================
// Stats
// ============================================

// GetStats retrieves service statistics
func (h *Handler) GetStats(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"websocket_connections": h.wsHub.GetClientCount(),
		"service":               "iot-backend-api",
		"version":               "1.0.0",
		"timestamp":             time.Now(),
	})
}

// ============================================
// Alerts
// ============================================

// GetRecentAlerts retrieves recent alerts
func (h *Handler) GetRecentAlerts(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "50")
	limit, _ := strconv.Atoi(limitStr)

	if limit > 200 {
		limit = 200
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	alerts, err := h.repo.GetRecentAlerts(ctx, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve alerts"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"alerts": alerts,
		"count":  len(alerts),
	})
}
