package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	// Server configuration
	ServerPort string
	ServerHost string

	// Database configuration
	DatabasePath string

	// InfluxDB configuration
	InfluxURL    string
	InfluxToken  string
	InfluxOrg    string
	InfluxBucket string

	// SMTP configuration
	SmtpHost     string
	SmtpPort     int
	SmtpUsername string
	SmtpPassword string
	SmtpFromEmail string
	SmtpFromName  string
	SmtpUseTLS    bool
	SmtpUseSSL    bool

	// Security configuration
	JWTSecret     string
	SessionSecret string
	BCryptCost    int

	// Docker configuration
	DockerHost string
	DockerPort string

	// Logging configuration
	LogLevel string
	LogFile  string

	// Timeouts
	RequestTimeout time.Duration
	DBTimeout      time.Duration
}

// LoadConfig loads configuration from environment variables with defaults
func LoadConfig() *Config {
	// Load .env file if it exists
	godotenv.Load()

	config := &Config{
		// Server defaults
		ServerPort: getEnv("SERVER_PORT", "9448"),
		ServerHost: getEnv("SERVER_HOST", "0.0.0.0"),

		// Database defaults
		DatabasePath: getEnv("DATABASE_PATH", "./data/dockscope.db"),

		// InfluxDB defaults
		InfluxURL:    getEnv("INFLUX_URL", "http://localhost:8086"),
		InfluxToken:  getEnv("INFLUX_TOKEN", ""), // Must be set via environment
		InfluxOrg:    getEnv("INFLUX_ORG", "dockscope"),
		InfluxBucket: getEnv("INFLUX_BUCKET", "dockscope-bucket"),

		// SMTP defaults
		SmtpHost:      getEnv("SMTP_HOST", ""),
		SmtpPort:      getEnvAsInt("SMTP_PORT", 587),
		SmtpUsername:  getEnv("SMTP_USERNAME", ""),
		SmtpPassword:  getEnv("SMTP_PASSWORD", ""),
		SmtpFromEmail: getEnv("SMTP_FROM_EMAIL", ""),
		SmtpFromName:  getEnv("SMTP_FROM_NAME", "DockScope Alerts"),
		SmtpUseTLS:    getEnvAsBool("SMTP_USE_TLS", true),
		SmtpUseSSL:    getEnvAsBool("SMTP_USE_SSL", false),

		// Security defaults
		JWTSecret:     getEnv("JWT_SECRET", ""), // Must be set via environment
		SessionSecret: getEnv("SESSION_SECRET", ""), // Must be set via environment
		BCryptCost:    getEnvAsInt("BCRYPT_COST", 12),

		// Docker defaults
		DockerHost: getEnv("DOCKER_HOST", "unix:///var/run/docker.sock"),
		DockerPort: getEnv("DOCKER_PORT", ""),

		// Logging defaults
		LogLevel: getEnv("LOG_LEVEL", "info"),
		LogFile:  getEnv("LOG_FILE", "dockscope.log"),

		// Timeout defaults
		RequestTimeout: getEnvAsDuration("REQUEST_TIMEOUT", 30*time.Second),
		DBTimeout:      getEnvAsDuration("DB_TIMEOUT", 10*time.Second),
	}

	// Validate required configuration
	config.validate()

	return config
}

// validate checks that required configuration is present
func (c *Config) validate() {
	if c.InfluxToken == "" {
		panic("INFLUX_TOKEN environment variable is required")
	}
	if c.JWTSecret == "" {
		panic("JWT_SECRET environment variable is required")
	}
	if c.SessionSecret == "" {
		panic("SESSION_SECRET environment variable is required")
	}
}

// Helper functions to get environment variables with defaults
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
} 