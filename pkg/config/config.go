package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config stores all runtime configuration loaded from environment variables.
type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	PORT       string
	GinMode    string
}

// LoadConfig reads environment variables from .env file and process environment.
func LoadConfig() (*Config, error) {
	err := godotenv.Load(".env")
	if err != nil {
    	fmt.Println("No .env file found, relying on system environment variables")
	}	

	cfg := &Config{
		DBHost:     getEnv("DB_HOST", ""),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", ""),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", ""),
		JWTSecret:  getEnv("JWT_SECRET", ""),
		PORT:       getEnv("PORT", "8080"),
		GinMode:    getEnv("GIN_MODE", "debug"),
	}

	if cfg.DBHost == "" || cfg.DBUser == "" || cfg.DBName == "" || cfg.JWTSecret == "" {
		return nil, fmt.Errorf("missing required environment variables: DB_HOST, DB_USER, DB_NAME, JWT_SECRET")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
