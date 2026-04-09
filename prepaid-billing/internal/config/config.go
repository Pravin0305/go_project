package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBUser     string
	DBPassword string
	DBName     string
	DBPort     string

	RazorpayKeyID     string
	RazorpayKeySecret string
}

// Load tries to load .env from common locations (CWD and parents), then reads OS env.
// This is Windows-friendly and avoids failing silently when running from cmd/api.
func Load() (*Config, error) {
	wd, _ := os.Getwd()

	candidates := []string{
		filepath.Join(wd, ".env"),
		filepath.Join(wd, "..", ".env"),
		filepath.Join(wd, "..", "..", ".env"),
		".env",
		"../.env",
		"../../.env",
	}

	for _, p := range candidates {
		_ = godotenv.Overload(p)
	}

	cfg := &Config{
		DBHost:     strings.TrimSpace(getEnv("DB_HOST", "localhost")),
		DBUser:     strings.TrimSpace(getEnv("DB_USER", "postgres")),
		DBPassword: strings.TrimSpace(getEnv("DB_PASSWORD", "")),
		DBName:     strings.TrimSpace(getEnv("DB_NAME", "prepaid_db")),
		DBPort:     strings.TrimSpace(getEnv("DB_PORT", "5432")),

		RazorpayKeyID:     strings.TrimSpace(getEnv("RAZORPAY_KEY_ID", "")),
		RazorpayKeySecret: strings.TrimSpace(getEnv("RAZORPAY_KEY_SECRET", "")),
	}

	if cfg.DBPassword == "" {
		return nil, fmt.Errorf("DB_PASSWORD is required (check .env path and key name)")
	}
	if cfg.DBName == "" {
		return nil, fmt.Errorf("DB_NAME is required")
	}

	return cfg, nil
}

func getEnv(key, defaultVal string) string {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	return v
}

func (c *Config) PostgresDSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		c.DBHost,
		c.DBUser,
		c.DBPassword,
		c.DBName,
		c.DBPort,
	)
}

