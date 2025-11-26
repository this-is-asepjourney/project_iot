package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds application configuration
type Config struct {
	// Database
	DatabaseURL string

	// Server
	ServerHost string
	ServerPort string

	// JWT
	JWTSecret          string
	JWTExpirationHours int

	// CORS
	CORSOrigins []string

	// Rate Limiting
	RateLimitRequests int
	RateLimitWindow   int

	// Logging
	LogLevel string
}

// Load loads configuration from environment variables
func Load() *Config {
	// Load .env file if exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		DatabaseURL:        getEnv("DATABASE_URL", "postgresql://iot_app:your_secure_password_here@localhost:5432/iot_monitoring"),
		ServerHost:         getEnv("GO_SERVICE_HOST", "0.0.0.0"),
		ServerPort:         getEnv("GO_SERVICE_PORT", "8080"),
		JWTSecret:          getEnv("JWT_SECRET", "your_jwt_secret_key_change_this_in_production"),
		JWTExpirationHours: getEnvAsInt("JWT_EXPIRATION_HOURS", 24),
		CORSOrigins:        []string{getEnv("CORS_ORIGINS", "http://localhost:3000")},
		RateLimitRequests:  getEnvAsInt("RATE_LIMIT_REQUESTS", 100),
		RateLimitWindow:    getEnvAsInt("RATE_LIMIT_WINDOW", 60),
		LogLevel:           getEnv("LOG_LEVEL", "info"),
	}
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt gets environment variable as integer with default value
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}
