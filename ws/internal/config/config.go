package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv             string
	AppKey             string
	AppPreviousKeys    []string
	BcryptRounds       int
	HTTPHost           string
	HTTPPort           string
	DatabaseURL        string
	CORSAllowedOrigins []string
	JWTSecret          string
	JWTTTLHours        int
}

func Load() (*Config, error) {
	_ = godotenv.Load() // ignore error if .env is missing

	bcryptRounds, err := parseBcryptRounds(getEnv("BCRYPT_ROUNDS", "12"))
	if err != nil {
		return nil, err
	}

	jwtTTLHours, err := strconv.Atoi(getEnv("JWT_TTL_HOURS", "24"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_TTL_HOURS %q: %w", getEnv("JWT_TTL_HOURS", "24"), err)
	}

	cfg := &Config{
		AppEnv:             getEnv("APP_ENV", "development"),
		AppKey:             getEnv("APP_KEY", ""),
		AppPreviousKeys:    parseCSV(getEnv("APP_PREVIOUS_KEYS", "")),
		BcryptRounds:       bcryptRounds,
		HTTPHost:           getEnv("HTTP_HOST", "0.0.0.0"),
		HTTPPort:           getEnv("HTTP_PORT", "8080"),
		DatabaseURL:        getEnv("DATABASE_URL", ""),
		CORSAllowedOrigins: parseCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173")),
		JWTSecret:          getEnv("JWT_SECRET", ""),
		JWTTTLHours:        jwtTTLHours,
	}

	if _, err := strconv.Atoi(cfg.HTTPPort); err != nil {
		return nil, fmt.Errorf("invalid HTTP_PORT %q: %w", cfg.HTTPPort, err)
	}

	if cfg.AppKey == "" {
		return nil, fmt.Errorf("APP_KEY is required (run: go run ./cmd/keygen)")
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}

	return cfg, nil
}

func (c *Config) Addr() string {
	return c.HTTPHost + ":" + c.HTTPPort
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func parseCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func parseBcryptRounds(value string) (int, error) {
	rounds, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid BCRYPT_ROUNDS %q: %w", value, err)
	}
	if rounds < 4 || rounds > 31 {
		return 0, fmt.Errorf("BCRYPT_ROUNDS must be between 4 and 31, got %d", rounds)
	}
	return rounds, nil
}

func (c *Config) IsAllowedOrigin(origin string) bool {
	for _, allowed := range c.CORSAllowedOrigins {
		if allowed == "*" || allowed == origin {
			return true
		}
	}
	return false
}
