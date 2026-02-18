package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/limon4ik-black/device-registry-service/internal/db"
)

type Config struct {
	Database     db.Config
	InputDir     string
	OutputDir    string
	ScanInterval time.Duration
	ServerPort   int
}

func Load() (*Config, error) {
	cfg := &Config{
		Database: db.Config{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			Name:     getEnv("DB_NAME", "device_registry"),
		},
		InputDir:     getEnv("INPUT_DIR", "./input"),
		OutputDir:    getEnv("OUTPUT_DIR", "./output"),
		ScanInterval: getEnvDuration("SCAN_INTERVAL", 30*time.Second),
		ServerPort:   getEnvInt("SERVER_PORT", 8080),
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	if c.InputDir == "" {
		return fmt.Errorf("INPUT_DIR is required")
	}
	if c.OutputDir == "" {
		return fmt.Errorf("OUTPUT_DIR is required")
	}
	return nil
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func getEnvInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return defaultVal
}

func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return defaultVal
}
