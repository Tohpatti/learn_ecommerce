package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	DatabaseURL    string
	AuthServiceURL string
	InternalAPIKey string
	RabbitMQURL    string
	AWSAccessKey   string
	AWSSecretKey   string
	AWSRegion      string
	AWSS3Bucket    string
}

func Load() (*Config, error) {
	if os.Getenv("APP_ENV") != "production" {
		if err := godotenv.Load(); err != nil {
			return nil, fmt.Errorf("error loading .env file: %w", err)
		}
	}

	cfg := &Config{
		Port:           getEnv("PORT", "3002"),
		DatabaseURL:    requireEnv("DATABASE_URL"),
		AuthServiceURL: requireEnv("AUTH_SERVICE_URL"),
		InternalAPIKey: requireEnv("INTERNAL_API_KEY"),
		RabbitMQURL:    requireEnv("RABBITMQ_URL"),
		AWSAccessKey:   requireEnv("AWS_ACCESS_KEY_ID"),
		AWSSecretKey:   requireEnv("AWS_SECRET_ACCESS_KEY"),
		AWSRegion:      getEnv("AWS_REGION", "ap-southeast-1"),
		AWSS3Bucket:    requireEnv("AWS_S3_BUCKET"),
	}

	return cfg, nil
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
