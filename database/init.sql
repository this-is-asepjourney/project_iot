-- IoT Monitoring Dashboard - Database Schema
-- PostgreSQL with TimescaleDB for time-series optimization

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Enable TimescaleDB extension (for time-series optimization)
CREATE EXTENSION IF NOT EXISTS timescaledb;

-- ============================================
-- Table: users
-- Purpose: Authentication and user management
-- ============================================
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(100),
    role VARCHAR(20) DEFAULT 'user' CHECK (role IN ('admin', 'user')),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- ============================================
-- Table: devices
-- Purpose: Master data for IoT devices
-- ============================================
CREATE TABLE devices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_id VARCHAR(50) UNIQUE NOT NULL, -- External device identifier (e.g., "device1", "ESP32-001")
    name VARCHAR(100) NOT NULL,
    description TEXT,
    location VARCHAR(200),
    device_type VARCHAR(50) DEFAULT 'sensor', -- sensor, actuator, gateway, etc.
    status VARCHAR(20) DEFAULT 'offline' CHECK (status IN ('online', 'offline', 'error', 'maintenance')),
    last_seen TIMESTAMP WITH TIME ZONE,
    metadata JSONB, -- Flexible field for device-specific data
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- ============================================
-- Table: sensor_logs
-- Purpose: Time-series sensor data
-- ============================================
CREATE TABLE sensor_logs (
    id UUID DEFAULT uuid_generate_v4(),
    device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    -- Sensor readings
    temperature DECIMAL(5,2), -- Celsius, e.g., -99.99 to 999.99
    humidity DECIMAL(5,2), -- Percentage, 0-100
    soil_moisture DECIMAL(5,2), -- Percentage, 0-100
    ph_level DECIMAL(4,2), -- pH scale, 0-14
    
    -- Additional fields for extensibility
    light_level DECIMAL(10,2), -- Lux
    pressure DECIMAL(10,2), -- hPa
    battery_level DECIMAL(5,2), -- Percentage, 0-100
    
    -- Raw data for future processing
    raw_data JSONB,
    
    PRIMARY KEY (device_id, timestamp)
);

-- Convert sensor_logs to TimescaleDB hypertable for time-series optimization
SELECT create_hypertable('sensor_logs', 'timestamp', 
    chunk_time_interval => INTERVAL '1 day',
    if_not_exists => TRUE
);

-- ============================================
-- Table: alerts
-- Purpose: Store alerts/notifications for anomalies
-- ============================================
CREATE TABLE alerts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    alert_type VARCHAR(50) NOT NULL, -- temperature_high, humidity_low, offline, etc.
    severity VARCHAR(20) DEFAULT 'info' CHECK (severity IN ('info', 'warning', 'critical')),
    message TEXT NOT NULL,
    is_acknowledged BOOLEAN DEFAULT false,
    acknowledged_at TIMESTAMP WITH TIME ZONE,
    acknowledged_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- ============================================
-- Indexes for performance optimization
-- ============================================

-- Users indexes
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);

-- Devices indexes
CREATE INDEX idx_devices_device_id ON devices(device_id);
CREATE INDEX idx_devices_status ON devices(status);
CREATE INDEX idx_devices_last_seen ON devices(last_seen DESC);

-- Sensor logs indexes (TimescaleDB automatically creates time index)
CREATE INDEX idx_sensor_logs_device_id ON sensor_logs(device_id);
CREATE INDEX idx_sensor_logs_timestamp_desc ON sensor_logs(timestamp DESC);

-- Alerts indexes
CREATE INDEX idx_alerts_device_id ON alerts(device_id);
CREATE INDEX idx_alerts_severity ON alerts(severity);
CREATE INDEX idx_alerts_is_acknowledged ON alerts(is_acknowledged);
CREATE INDEX idx_alerts_created_at ON alerts(created_at DESC);

-- ============================================
-- Functions and Triggers
-- ============================================

-- Function: Update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger: Auto-update updated_at for users
CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Trigger: Auto-update updated_at for devices
CREATE TRIGGER update_devices_updated_at
    BEFORE UPDATE ON devices
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ============================================
-- Data Retention Policy (30 days)
-- ============================================

-- Drop sensor data older than 30 days
SELECT add_retention_policy('sensor_logs', INTERVAL '30 days', if_not_exists => TRUE);

-- ============================================
-- Continuous Aggregates for Performance
-- ============================================

-- Hourly aggregates for sensor data
CREATE MATERIALIZED VIEW sensor_logs_hourly
WITH (timescaledb.continuous) AS
SELECT 
    device_id,
    time_bucket('1 hour', timestamp) AS bucket,
    AVG(temperature) as avg_temperature,
    MIN(temperature) as min_temperature,
    MAX(temperature) as max_temperature,
    AVG(humidity) as avg_humidity,
    MIN(humidity) as min_humidity,
    MAX(humidity) as max_humidity,
    AVG(soil_moisture) as avg_soil_moisture,
    AVG(ph_level) as avg_ph_level,
    COUNT(*) as reading_count
FROM sensor_logs
GROUP BY device_id, bucket;

-- Add refresh policy for continuous aggregate
SELECT add_continuous_aggregate_policy('sensor_logs_hourly',
    start_offset => INTERVAL '3 hours',
    end_offset => INTERVAL '1 hour',
    schedule_interval => INTERVAL '1 hour',
    if_not_exists => TRUE
);

-- Daily aggregates for long-term trends
CREATE MATERIALIZED VIEW sensor_logs_daily
WITH (timescaledb.continuous) AS
SELECT 
    device_id,
    time_bucket('1 day', timestamp) AS bucket,
    AVG(temperature) as avg_temperature,
    MIN(temperature) as min_temperature,
    MAX(temperature) as max_temperature,
    AVG(humidity) as avg_humidity,
    MIN(humidity) as min_humidity,
    MAX(humidity) as max_humidity,
    AVG(soil_moisture) as avg_soil_moisture,
    AVG(ph_level) as avg_ph_level,
    COUNT(*) as reading_count
FROM sensor_logs
GROUP BY device_id, bucket;

-- Add refresh policy for daily aggregate
SELECT add_continuous_aggregate_policy('sensor_logs_daily',
    start_offset => INTERVAL '3 days',
    end_offset => INTERVAL '1 day',
    schedule_interval => INTERVAL '1 day',
    if_not_exists => TRUE
);

-- ============================================
-- Seed Data (for testing)
-- ============================================

-- Insert default admin user (password: admin123 - CHANGE IN PRODUCTION!)
-- Password hash is bcrypt hash of "admin123"
INSERT INTO users (username, email, password_hash, full_name, role) VALUES
('admin', 'admin@iot-dashboard.local', '$2b$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewY5GyYqVr/qvIyW', 'System Administrator', 'admin');

-- Insert sample devices
INSERT INTO devices (device_id, name, description, location, device_type, status) VALUES
('device1', 'Greenhouse Sensor 1', 'Temperature and humidity sensor in greenhouse A', 'Greenhouse A - Section 1', 'sensor', 'offline'),
('device2', 'Soil Monitor 1', 'Soil moisture and pH sensor', 'Field B - Row 3', 'sensor', 'offline'),
('device3', 'Weather Station', 'Outdoor weather monitoring', 'Rooftop - Building 1', 'sensor', 'offline');

-- ============================================
-- Useful Views
-- ============================================

-- View: Latest sensor reading per device
CREATE VIEW latest_sensor_readings AS
SELECT DISTINCT ON (device_id)
    device_id,
    timestamp,
    temperature,
    humidity,
    soil_moisture,
    ph_level,
    battery_level
FROM sensor_logs
ORDER BY device_id, timestamp DESC;

-- View: Device status with latest reading
CREATE VIEW device_status_overview AS
SELECT 
    d.id,
    d.device_id,
    d.name,
    d.location,
    d.status,
    d.last_seen,
    l.timestamp as last_reading_time,
    l.temperature,
    l.humidity,
    l.soil_moisture,
    l.ph_level,
    l.battery_level
FROM devices d
LEFT JOIN latest_sensor_readings l ON d.id = l.device_id;

-- ============================================
-- Grant Permissions (adjust as needed)
-- ============================================

-- Create application user (used by Python/Go services)
-- Run this separately or adjust credentials as needed
-- CREATE USER iot_app WITH PASSWORD 'your_secure_password';
-- GRANT CONNECT ON DATABASE iot_monitoring TO iot_app;
-- GRANT USAGE ON SCHEMA public TO iot_app;
-- GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO iot_app;
-- GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO iot_app;

COMMENT ON TABLE users IS 'User accounts for dashboard access';
COMMENT ON TABLE devices IS 'IoT device registry';
COMMENT ON TABLE sensor_logs IS 'Time-series sensor data with TimescaleDB optimization';
COMMENT ON TABLE alerts IS 'System alerts and notifications';
COMMENT ON VIEW latest_sensor_readings IS 'Latest sensor reading for each device';
COMMENT ON VIEW device_status_overview IS 'Combined device status with latest readings';
