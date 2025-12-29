package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Environment string
	ServerPort  string
	Database    DatabaseConfig
	Redis       RedisConfig
	JWT         JWTConfig
	WhatsApp    WhatsAppConfig
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type JWTConfig struct {
	Secret     string
	Expiration time.Duration
}

type WhatsAppConfig struct {
	APIToken   string
	PhoneID    string
	WebhookKey string
}

func LoadConfig() *Config {
	// Load .env file in development
	if os.Getenv("GO_ENV") != "production" {
		_ = godotenv.Load()
	}

	// Parse Redis DB
	redisDB, _ := strconv.Atoi(os.Getenv("REDIS_DB"))

	// Parse JWT expiration
	jwtExp, _ := strconv.Atoi(os.Getenv("JWT_EXPIRATION_HOURS"))

	return &Config{
		Environment: getEnv("GO_ENV", "development"),
		ServerPort:  getEnv("PORT", "8080"),
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "laundry_user"),
			Password: getEnv("DB_PASSWORD", "laundry_password"),
			Name:     getEnv("DB_NAME", "baracaat_laundry"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       redisDB,
		},
		JWT: JWTConfig{
			Secret:     getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
			Expiration: time.Duration(jwtExp) * time.Hour,
		},
		WhatsApp: WhatsAppConfig{
			APIToken:   getEnv("WHATSAPP_API_TOKEN", ""),
			PhoneID:    getEnv("WHATSAPP_PHONE_ID", ""),
			WebhookKey: getEnv("WHATSAPP_WEBHOOK_KEY", ""),
		},
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
