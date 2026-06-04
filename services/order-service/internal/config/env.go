package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port              string
	DatabaseURL       string
	AuthServiceURL    string
	ProductServiceURL string
	InternalAPIKey    string
	RabbitMQURL       string
}

func Load() (*Config, error) {
	if os.Getenv("APP_ENV") != "production" {
		if err := godotenv.Load(); err != nil {
			return nil, fmt.Errorf("error loading .env file: %w", err)
		}
	}

	return &Config{
		Port:              getEnv("PORT", "3003"),
		DatabaseURL:       requireEnv("DATABASE_URL"),
		AuthServiceURL:    requireEnv("AUTH_SERVICE_URL"),
		ProductServiceURL: requireEnv("PRODUCT_SERVICE_URL"),
		InternalAPIKey:    requireEnv("INTERNAL_API_KEY"),
		RabbitMQURL:       requireEnv("RABBITMQ_URL"),
	}, nil
}

func requireEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		panic(fmt.Sprintf("Missing required environment variable: %s", key))
	}
	return val
}

func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}
