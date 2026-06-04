package main

import (
	"log"
	"order-service/internal/config"
	"order-service/internal/order"
	"order-service/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	logger, err := config.NewLogger("order-service")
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

	// Start consumer
	orderRepo := order.NewRepository(db)

	// Consumer 1 — stock.updated dari product-service
	stockConsumer, err := order.NewConsumer(rmq, orderRepo, logger)
	if err != nil {
		log.Fatalf("Failed to create stock consumer: %v", err)
	}
	stockConsumer.Start()

	// Consumer 2 — payment.completed dari payment-service
	paymentConsumer, err := order.NewPaymentConsumer(rmq, orderRepo)
	if err != nil {
		log.Fatalf("Failed to create payment consumer: %v", err)
	}
	paymentConsumer.Start()

	// Start HTTP server
	srv := server.New(cfg, db, rmq, logger)
	if err := srv.Start(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
