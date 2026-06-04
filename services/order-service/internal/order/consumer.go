package order

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"order-service/internal/messaging"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

type StockUpdatedEvent struct {
	OrderID string `json:"orderId"`
	Success bool   `json:"success"`
}

type Consumer struct {
	conn   *amqp.Connection
	repo   *Repository
	logger *zap.Logger
}

func NewConsumer(conn *amqp.Connection, repo *Repository, logger *zap.Logger) (*Consumer, error) {
	c := &Consumer{conn: conn, repo: repo, logger: logger}

	if err := c.setup(); err != nil {
		return nil, err
	}

	return c, nil
}

func (c *Consumer) setup() error {
	ch, err := c.conn.Channel()
	if err != nil {
		return fmt.Errorf("failed to open channel: %w", err)
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(
		messaging.ExchangeName,
		"direct",
		true, false, false, false, nil,
	); err != nil {
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	queue, err := ch.QueueDeclare(
		messaging.EventStockUpdated,
		true, false, false, false, nil,
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	return ch.QueueBind(
		queue.Name,
		messaging.EventStockUpdated,
		messaging.ExchangeName,
		false, nil,
	)
}

func (c *Consumer) Start() {
	ch, err := c.conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open channel: %v", err)
	}

	msgs, err := ch.Consume(
		messaging.EventStockUpdated,
		"", false, false, false, false, nil,
	)
	if err != nil {
		log.Fatalf("Failed to consume: %v", err)
	}

	log.Println("🛒 Order service listening for stock.updated events...")

	go func() {
		for msg := range msgs {
			if err := c.handleStockUpdated(msg); err != nil {
				log.Printf("❌ Failed to process stock.updated: %v", err)
				msg.Nack(false, true)
			} else {
				msg.Ack(false)
			}
		}
	}()
}

func (c *Consumer) handleStockUpdated(msg amqp.Delivery) error {
	var event StockUpdatedEvent
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		c.logger.Error("Failed to unmarshal stock.updated event", zap.Error(err))
		return err
	}

	c.logger.Info("Received stock.updated event",
		zap.String("orderId", event.OrderID),
		zap.Bool("success", event.Success))

	ctx := context.Background()

	status := StatusConfirmed
	if !event.Success {
		status = StatusCancelled
	}

	if err := c.repo.UpdateOrderStatus(ctx, event.OrderID, status); err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	c.logger.Info("Order status updated",
		zap.String("orderId", event.OrderID),
		zap.String("status", string(status)))

	return nil
}
