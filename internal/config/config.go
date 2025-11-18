package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                 string
	DatabaseURL          string
	JWTSecret            string
	JWTExpiryHours       int
	JWTRefreshExpiryDays int
	AnonRateLimit        int
	UserRateLimit        int
	SMTPHost             string
	SMTPPort             int
	SMTPUser             string
	SMTPPassword         string
	FromEmail            string
}

func Load() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	jwtExpiryHours, _ := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))
	jwtRefreshExpiryDays, _ := strconv.Atoi(getEnv("JWT_REFRESH_EXPIRY_DAYS", "7"))
	anonRateLimit, _ := strconv.Atoi(getEnv("ANON_RATE_LIMIT", "100"))
	userRateLimit, _ := strconv.Atoi(getEnv("USER_RATE_LIMIT", "1000"))
	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))

	return &Config{
		Port:                 getEnv("PORT", "8080"),
		DatabaseURL:          getEnv("DATABASE_URL", "./streaming.db"),
		JWTSecret:            getEnv("JWT_SECRET", "default-secret-key-change-in-production"),
		JWTExpiryHours:       jwtExpiryHours,
		JWTRefreshExpiryDays: jwtRefreshExpiryDays,
		AnonRateLimit:        anonRateLimit,
		UserRateLimit:        userRateLimit,
		SMTPHost:             getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:             smtpPort,
		SMTPUser:             getEnv("SMTP_USER", ""),
		SMTPPassword:         getEnv("SMTP_PASSWORD", ""),
		FromEmail:            getEnv("FROM_EMAIL", "noreply@streamingplatform.com"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
