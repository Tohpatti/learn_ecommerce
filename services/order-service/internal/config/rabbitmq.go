package config

import (
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func NewRabbitMQConn(cfg *Config) (*amqp.Connection, error) {
	var conn *amqp.Connection
	var err error

	// Exponential backoff — jeda makin lama kalau terus gagal
	delays := []time.Duration{
		2 * time.Second,
		4 * time.Second,
		8 * time.Second,
		15 * time.Second,
		30 * time.Second,
	}

	for attempt, delay := range delays {
		conn, err = amqp.Dial(cfg.RabbitMQURL)
		if err == nil {
			log.Println("✅ RabbitMQ connected")
			return conn, nil
		}

		log.Printf("⏳ RabbitMQ not ready (attempt %d/%d), retrying in %s...",
			attempt+1, len(delays), delay)
		time.Sleep(delay)
	}

	return nil, fmt.Errorf("failed to connect to RabbitMQ after %d attempts: %w",
		len(delays), err)
}
