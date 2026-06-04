package main

import (
	"log"

	"product-service/internal/config"
	"product-service/internal/messaging"
	"product-service/internal/server"

	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	logger, err := config.NewLogger("product-service")
	if err != nil {
		log.Fatalf("Failed to create logger: %v", err)
	}
	defer logger.Sync()

	db, err := config.NewDBPool(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	logger.Info("Database connected")

	rmq, err := config.NewRabbitMQConn(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer rmq.Close()
	logger.Info("RabbitMQ connected")

	s3Client, err := config.NewS3Client(cfg)
	if err != nil {
		log.Fatalf("Failed to create S3 client: %v", err)
	}
	logger.Info("S3 client initialized")

	consumer, err := messaging.NewConsumer(rmq, db, cfg.RabbitMQURL, logger)
	if err != nil {
		log.Fatalf("Failed to create consumer: %v", err)
	}
	consumer.Start()

	srv := server.New(cfg, db, rmq, s3Client, logger)
	if err := srv.Start(); err != nil {
		logger.Fatal("Server failed", zap.Error(err))
	}
}
