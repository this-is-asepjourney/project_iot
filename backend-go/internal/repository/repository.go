package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/iot-monitoring/backend/internal/database"
	"github.com/iot-monitoring/backend/internal/models"
	"github.com/jackc/pgx/v5"
)

// Repository handles database operations
type Repository struct {
	db *database.DB
}

// New creates a new repository
func New(db *database.DB) *Repository {
	return &Repository{db: db}
}

// ============================================
// Device Operations
// ============================================

// GetAllDevices retrieves all devices
func (r *Repository) GetAllDevices(ctx context.Context) ([]models.Device, error) {
	query := `
		SELECT id, device_id, name, description, location, device_type, 
		       status, last_seen, metadata, created_at, updated_at
		FROM devices
		ORDER BY created_at DESC
	`

	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query devices: %w", err)
	}
	defer rows.Close()

	var devices []models.Device
	for rows.Next() {
		var device models.Device
		err := rows.Scan(
			&device.ID, &device.DeviceID, &device.Name, &device.Description,
			&device.Location, &device.DeviceType, &device.Status, &device.LastSeen,
			&device.Metadata, &device.CreatedAt, &device.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan device: %w", err)
		}
		devices = append(devices, device)
	}

	return devices, nil
}

// GetDeviceByID retrieves a device by UUID
func (r *Repository) GetDeviceByID(ctx context.Context, id uuid.UUID) (*models.Device, error) {
	query := `
		SELECT id, device_id, name, description, location, device_type,
		       status, last_seen, metadata, created_at, updated_at
		FROM devices
		WHERE id = $1
	`

	var device models.Device
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&device.ID, &device.DeviceID, &device.Name, &device.Description,
		&device.Location, &device.DeviceType, &device.Status, &device.LastSeen,
		&device.Metadata, &device.CreatedAt, &device.UpdatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("device not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get device: %w", err)
	}

	return &device, nil
}

// GetDeviceByDeviceID retrieves a device by device_id string
func (r *Repository) GetDeviceByDeviceID(ctx context.Context, deviceID string) (*models.Device, error) {
	query := `
		SELECT id, device_id, name, description, location, device_type,
		       status, last_seen, metadata, created_at, updated_at
		FROM devices
		WHERE device_id = $1
	`

	var device models.Device
	err := r.db.Pool.QueryRow(ctx, query, deviceID).Scan(
		&device.ID, &device.DeviceID, &device.Name, &device.Description,
		&device.Location, &device.DeviceType, &device.Status, &device.LastSeen,
		&device.Metadata, &device.CreatedAt, &device.UpdatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("device not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get device: %w", err)
	}

	return &device, nil
}

// ============================================
// Sensor Log Operations
// ============================================

// GetLatestSensorLog retrieves the latest sensor reading for a device
func (r *Repository) GetLatestSensorLog(ctx context.Context, deviceID uuid.UUID) (*models.SensorLog, error) {
	query := `
		SELECT id, device_id, timestamp, temperature, humidity, soil_moisture,
		       ph_level, light_level, pressure, battery_level, raw_data
		FROM sensor_logs
		WHERE device_id = $1
		ORDER BY timestamp DESC
		LIMIT 1
	`

	var log models.SensorLog
	err := r.db.Pool.QueryRow(ctx, query, deviceID).Scan(
		&log.ID, &log.DeviceID, &log.Timestamp, &log.Temperature,
		&log.Humidity, &log.SoilMoisture, &log.PHLevel, &log.LightLevel,
		&log.Pressure, &log.BatteryLevel, &log.RawData,
	)

	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("no sensor data found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get latest sensor log: %w", err)
	}

	return &log, nil
}

// GetSensorLogs retrieves sensor logs for a device with time range and pagination
func (r *Repository) GetSensorLogs(ctx context.Context, deviceID uuid.UUID, startTime, endTime time.Time, limit, offset int) ([]models.SensorLog, error) {
	query := `
		SELECT id, device_id, timestamp, temperature, humidity, soil_moisture,
		       ph_level, light_level, pressure, battery_level, raw_data
		FROM sensor_logs
		WHERE device_id = $1 AND timestamp >= $2 AND timestamp <= $3
		ORDER BY timestamp DESC
		LIMIT $4 OFFSET $5
	`

	rows, err := r.db.Pool.Query(ctx, query, deviceID, startTime, endTime, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query sensor logs: %w", err)
	}
	defer rows.Close()

	var logs []models.SensorLog
	for rows.Next() {
		var log models.SensorLog
		err := rows.Scan(
			&log.ID, &log.DeviceID, &log.Timestamp, &log.Temperature,
			&log.Humidity, &log.SoilMoisture, &log.PHLevel, &log.LightLevel,
			&log.Pressure, &log.BatteryLevel, &log.RawData,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan sensor log: %w", err)
		}
		logs = append(logs, log)
	}

	return logs, nil
}

// GetHourlyAggregates retrieves hourly aggregated sensor data
func (r *Repository) GetHourlyAggregates(ctx context.Context, deviceID uuid.UUID, startTime, endTime time.Time) ([]models.SensorAggregates, error) {
	query := `
		SELECT device_id, bucket, avg_temperature, min_temperature, max_temperature,
		       avg_humidity, min_humidity, max_humidity, avg_soil_moisture,
		       avg_ph_level, reading_count
		FROM sensor_logs_hourly
		WHERE device_id = $1 AND bucket >= $2 AND bucket <= $3
		ORDER BY bucket DESC
	`

	rows, err := r.db.Pool.Query(ctx, query, deviceID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query hourly aggregates: %w", err)
	}
	defer rows.Close()

	var aggregates []models.SensorAggregates
	for rows.Next() {
		var agg models.SensorAggregates
		err := rows.Scan(
			&agg.DeviceID, &agg.Bucket, &agg.AvgTemperature, &agg.MinTemperature,
			&agg.MaxTemperature, &agg.AvgHumidity, &agg.MinHumidity, &agg.MaxHumidity,
			&agg.AvgSoilMoisture, &agg.AvgPHLevel, &agg.ReadingCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan aggregate: %w", err)
		}
		aggregates = append(aggregates, agg)
	}

	return aggregates, nil
}

// GetDailyAggregates retrieves daily aggregated sensor data
func (r *Repository) GetDailyAggregates(ctx context.Context, deviceID uuid.UUID, startTime, endTime time.Time) ([]models.SensorAggregates, error) {
	query := `
		SELECT device_id, bucket, avg_temperature, min_temperature, max_temperature,
		       avg_humidity, min_humidity, max_humidity, avg_soil_moisture,
		       avg_ph_level, reading_count
		FROM sensor_logs_daily
		WHERE device_id = $1 AND bucket >= $2 AND bucket <= $3
		ORDER BY bucket DESC
	`

	rows, err := r.db.Pool.Query(ctx, query, deviceID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to query daily aggregates: %w", err)
	}
	defer rows.Close()

	var aggregates []models.SensorAggregates
	for rows.Next() {
		var agg models.SensorAggregates
		err := rows.Scan(
			&agg.DeviceID, &agg.Bucket, &agg.AvgTemperature, &agg.MinTemperature,
			&agg.MaxTemperature, &agg.AvgHumidity, &agg.MinHumidity, &agg.MaxHumidity,
			&agg.AvgSoilMoisture, &agg.AvgPHLevel, &agg.ReadingCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan aggregate: %w", err)
		}
		aggregates = append(aggregates, agg)
	}

	return aggregates, nil
}

// ============================================
// User Operations
// ============================================

// GetUserByUsername retrieves a user by username
func (r *Repository) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, full_name, role, is_active, created_at, updated_at
		FROM users
		WHERE username = $1
	`

	var user models.User
	err := r.db.Pool.QueryRow(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.FullName, &user.Role, &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

// ============================================
// Alert Operations
// ============================================

// GetRecentAlerts retrieves recent alerts
func (r *Repository) GetRecentAlerts(ctx context.Context, limit int) ([]models.Alert, error) {
	query := `
		SELECT id, device_id, alert_type, severity, message, is_acknowledged,
		       acknowledged_at, acknowledged_by, created_at
		FROM alerts
		ORDER BY created_at DESC
		LIMIT $1
	`

	rows, err := r.db.Pool.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query alerts: %w", err)
	}
	defer rows.Close()

	var alerts []models.Alert
	for rows.Next() {
		var alert models.Alert
		err := rows.Scan(
			&alert.ID, &alert.DeviceID, &alert.AlertType, &alert.Severity,
			&alert.Message, &alert.IsAcknowledged, &alert.AcknowledgedAt,
			&alert.AcknowledgedBy, &alert.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan alert: %w", err)
		}
		alerts = append(alerts, alert)
	}

	return alerts, nil
}
