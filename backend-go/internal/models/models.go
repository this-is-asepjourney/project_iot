package models

import (
	"time"

	"github.com/google/uuid"
)

// Device represents an IoT device
type Device struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	DeviceID    string     `json:"device_id" db:"device_id"`
	Name        string     `json:"name" db:"name"`
	Description *string    `json:"description,omitempty" db:"description"`
	Location    *string    `json:"location,omitempty" db:"location"`
	DeviceType  string     `json:"device_type" db:"device_type"`
	Status      string     `json:"status" db:"status"`
	LastSeen    *time.Time `json:"last_seen,omitempty" db:"last_seen"`
	Metadata    *string    `json:"metadata,omitempty" db:"metadata"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// SensorLog represents sensor data reading
type SensorLog struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	DeviceID     uuid.UUID  `json:"device_id" db:"device_id"`
	Timestamp    time.Time  `json:"timestamp" db:"timestamp"`
	Temperature  *float64   `json:"temperature,omitempty" db:"temperature"`
	Humidity     *float64   `json:"humidity,omitempty" db:"humidity"`
	SoilMoisture *float64   `json:"soil_moisture,omitempty" db:"soil_moisture"`
	PHLevel      *float64   `json:"ph_level,omitempty" db:"ph_level"`
	LightLevel   *float64   `json:"light_level,omitempty" db:"light_level"`
	Pressure     *float64   `json:"pressure,omitempty" db:"pressure"`
	BatteryLevel *float64   `json:"battery_level,omitempty" db:"battery_level"`
	RawData      *string    `json:"raw_data,omitempty" db:"raw_data"`
}

// SensorLogWithDevice combines sensor log with device info
type SensorLogWithDevice struct {
	SensorLog
	DeviceName string `json:"device_name" db:"device_name"`
}

// DeviceWithLatestReading combines device with latest sensor reading
type DeviceWithLatestReading struct {
	Device
	LatestReading *SensorLog `json:"latest_reading,omitempty"`
}

// User represents a dashboard user
type User struct {
	ID           uuid.UUID `json:"id" db:"id"`
	Username     string    `json:"username" db:"username"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	FullName     *string   `json:"full_name,omitempty" db:"full_name"`
	Role         string    `json:"role" db:"role"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// Alert represents a system alert
type Alert struct {
	ID              uuid.UUID  `json:"id" db:"id"`
	DeviceID        uuid.UUID  `json:"device_id" db:"device_id"`
	AlertType       string     `json:"alert_type" db:"alert_type"`
	Severity        string     `json:"severity" db:"severity"`
	Message         string     `json:"message" db:"message"`
	IsAcknowledged  bool       `json:"is_acknowledged" db:"is_acknowledged"`
	AcknowledgedAt  *time.Time `json:"acknowledged_at,omitempty" db:"acknowledged_at"`
	AcknowledgedBy  *uuid.UUID `json:"acknowledged_by,omitempty" db:"acknowledged_by"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
}

// SensorAggregates represents aggregated sensor data
type SensorAggregates struct {
	DeviceID       uuid.UUID `json:"device_id" db:"device_id"`
	Bucket         time.Time `json:"bucket" db:"bucket"`
	AvgTemperature *float64  `json:"avg_temperature,omitempty" db:"avg_temperature"`
	MinTemperature *float64  `json:"min_temperature,omitempty" db:"min_temperature"`
	MaxTemperature *float64  `json:"max_temperature,omitempty" db:"max_temperature"`
	AvgHumidity    *float64  `json:"avg_humidity,omitempty" db:"avg_humidity"`
	MinHumidity    *float64  `json:"min_humidity,omitempty" db:"min_humidity"`
	MaxHumidity    *float64  `json:"max_humidity,omitempty" db:"max_humidity"`
	AvgSoilMoisture *float64 `json:"avg_soil_moisture,omitempty" db:"avg_soil_moisture"`
	AvgPHLevel     *float64  `json:"avg_ph_level,omitempty" db:"avg_ph_level"`
	ReadingCount   int64     `json:"reading_count" db:"reading_count"`
}

// HealthCheck represents service health status
type HealthCheck struct {
	Status            string    `json:"status"`
	Service           string    `json:"service"`
	Timestamp         time.Time `json:"timestamp"`
	DatabaseConnected bool      `json:"database_connected"`
}
