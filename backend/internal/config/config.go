package config

import (
	"log"
	"os"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	CORS     CORSConfig
}

type ServerConfig struct {
	Port string
	Mode string
}

type CORSConfig struct {
	AllowedOrigins string // Comma-separated list of allowed origins
	Environment    string // "development" or "production"
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type JWTConfig struct {
	Secret    string
	ExpiresIn time.Duration
}

func Load() *Config {
	// Load .env file - try multiple locations
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")     // Current directory
	viper.AddConfigPath("..")    // Parent directory
	viper.AddConfigPath("../..") // Root directory
	viper.AutomaticEnv()         // Also read from environment variables
	_ = viper.ReadInConfig()     // Ignore error if .env doesn't exist

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			log.Println("No .env file found, using environment variables or defaults.")
		} else {
			log.Fatalf("Error reading config file: %s", err)
		}
	}

	// Debug: check what was loaded
	// host := getEnv("POSTGRES_HOST", "localhost")
	// userDb := getEnv("POSTGRES_USER", "")
	// passwordDb := getEnv("POSTGRES_PASSWORD", "")
	// jwtsecret := getEnv("JWT_SECRET", "")

	// log.Printf("DEBUG: POSTGRES_HOST = %s", host)
	// log.Printf("DEBUG: POSTGRES_USER = %s", userDb)
	// log.Printf("DEBUG: POSTGRES_PASSWORD = %s", passwordDb)
	// log.Printf("DEBUG: JwtSecret = %s", jwtsecret)

	viper.AutomaticEnv()

	cfg := &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Mode: getEnv("GIN_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("POSTGRES_HOST", "localhost"),
			Port:     getEnv("POSTGRES_PORT", "5432"),
			User:     getEnv("POSTGRES_USER", ""),
			Password: getEnv("POSTGRES_PASSWORD", ""),
			DBName:   getEnv("POSTGRES_DB", "hospital_middleware"),
			SSLMode:  getEnv("POSTGRES_SSL_MODE", "disable"),
		},
		JWT: JWTConfig{
			Secret:    getEnv("JWT_SECRET", ""),
			ExpiresIn: parseDuration(getEnv("JWT_EXPIRY", "24h")),
		},
		CORS: CORSConfig{
			AllowedOrigins: getEnv("CORS_ALLOWED_ORIGINS", "*"), // "*" for development, specific domains for production
			Environment:    getEnv("ENVIRONMENT", "development"),
		},
	}

	// Validate required configuration
	if cfg.Database.User == "" || cfg.Database.Password == "" {
		log.Fatal("Required database credentials not provided")
	}
	if cfg.JWT.Secret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	return cfg
}

func getEnv(key, defaultValue string) string {
	// Try environment variable first
	if value := os.Getenv(key); value != "" {
		return value
	}
	// Try viper (from .env file)
	if value := viper.GetString(key); value != "" {
		return value
	}
	// Return default value
	return defaultValue
}

func parseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		log.Printf("Warning: Failed to parse duration %s, using default 24h", s)
		return 24 * time.Hour
	}
	return d
}
