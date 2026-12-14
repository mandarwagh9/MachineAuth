package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                int
	Env                 string
	BaseURL             string
	DatabaseURL         string
	JWTSigningAlgorithm string
	JWTKeyID            string
	JWTKeyPath          string
	JWTExpirySeconds    int
	JWTIssuer           string
	AllowedOrigins      string
	RequireHTTPS        bool
	AdminEmail          string
	AdminPassword       string
	WebhookWorkerCount  int
	WebhookMaxRetries   int
	WebhookTimeoutSecs  int
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Port:                getEnvInt("PORT", 8080),
		Env:                 getEnv("ENV", "development"),
		BaseURL:             getEnv("BASE_URL", "http://localhost:8080"),
		DatabaseURL:         getEnv("DATABASE_URL", "json:machineauth.json"),
		JWTSigningAlgorithm: getEnv("JWT_SIGNING_ALGORITHM", "RS256"),
		JWTKeyID:            getEnv("JWT_KEY_ID", "key-1"),
		JWTKeyPath:          getEnv("JWT_KEY_PATH", "keys"),
		JWTExpirySeconds:    getEnvInt("JWT_ACCESS_TOKEN_EXPIRY", 3600),
		JWTIssuer:           getEnv("JWT_ISSUER", "https://auth.machineauth.local"),
		AllowedOrigins:      getEnv("ALLOWED_ORIGINS", "http://localhost:3000"),
		RequireHTTPS:        getEnvBool("REQUIRE_HTTPS", false),
		AdminEmail:          getEnv("ADMIN_EMAIL", "admin@example.com"),
		AdminPassword:       getEnv("ADMIN_PASSWORD", ""),
		WebhookWorkerCount:  getEnvInt("WEBHOOK_WORKER_COUNT", 3),
		WebhookMaxRetries:   getEnvInt("WEBHOOK_MAX_RETRIES", 10),
		WebhookTimeoutSecs:  getEnvInt("WEBHOOK_TIMEOUT_SECS", 10),
	}

	if cfg.Env == "development" {
		cfg.JWTExpirySeconds = 86400
	}

	if cfg.AdminPassword == "" {
		return nil, fmt.Errorf("ADMIN_PASSWORD must be set")
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true" || value == "1"
	}
	return defaultValue
}

func (c *Config) GetTokenExpiry() time.Duration {
	return time.Duration(c.JWTExpirySeconds) * time.Second
}
