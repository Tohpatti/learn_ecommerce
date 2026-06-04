package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"

	"product-service/internal/product"
)

type OrderCreatedEvent struct {
	OrderID string             `json:"orderId"`
	Items   []OrderItemPayload `json:"items"`
}

type OrderItemPayload struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

type StockUpdatedEvent struct {
	OrderID string `json:"orderId"`
	Success bool   `json:"success"`
}

type Consumer struct {
	conn      *amqp.Connection
	repo      *product.Repository
	publisher *Publisher
	logger    *zap.Logger
}

func NewConsumer(conn *amqp.Connection, db *pgxpool.Pool, rmqURL string, logger *zap.Logger) (*Consumer, error) {
	publisher, err := NewPublisher(rmqURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create publisher: %w", err)
	}

	c := &Consumer{
		conn:      conn,
		repo:      product.NewRepository(db),
		publisher: publisher,
		logger:    logger,
	}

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

	// Declare exchange
	if err := ch.ExchangeDeclare(
		ExchangeName,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	// Declare queue untuk order.created
	queue, err := ch.QueueDeclare(
		EventOrderCreated,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	// Bind queue ke exchange
	return ch.QueueBind(
		queue.Name,
		EventOrderCreated,
		ExchangeName,
		false,
		nil,
	)
}

func (c *Consumer) Start() {
	ch, err := c.conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open channel: %v", err)
	}

	msgs, err := ch.Consume(
		EventOrderCreated,
		"",
		false, // manual ack
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to consume: %v", err)
	}

	log.Println("📦 Product service listening for order.created events...")

	// Jalankan di goroutine — tidak blocking main thread
	go func() {
		for msg := range msgs {
			if err := c.handleOrderCreated(msg); err != nil {
				log.Printf("❌ Failed to process order.created: %v", err)
				// Nack — kembalikan ke queue untuk di-retry
				msg.Nack(false, true)
			} else {
				// Ack — tandai pesan berhasil diproses
				msg.Ack(false)
			}
		}
	}()
}

func (c *Consumer) handleOrderCreated(msg amqp.Delivery) error {
	var event OrderCreatedEvent
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		c.logger.Error("Failed to unmarshal order.created event", zap.Error(err))
		return err
	}

	c.logger.Info("Processing order.created",
		zap.String("orderId", event.OrderID),
		zap.Int("itemCount", len(event.Items)),
	)

	ctx := context.Background()
	success := true

	for _, item := range event.Items {
		if err := c.repo.DecreaseStock(ctx, item.ProductID, item.Quantity); err != nil {
			c.logger.Error("Failed to decrease stock",
				zap.String("productId", item.ProductID),
				zap.Int("quantity", item.Quantity),
				zap.Error(err),
			)
			success = false
			break
		}

		c.logger.Info("Stock decreased",
			zap.String("productId", item.ProductID),
			zap.Int("quantity", item.Quantity),
		)
	}

	// Publish stock.updated event ke order-service
	stockEvent := StockUpdatedEvent{
		OrderID: event.OrderID,
		Success: success,
	}

	if err := c.publisher.Publish(ctx, EventStockUpdated, stockEvent); err != nil {
		c.logger.Warn("Failed to publish stock.updated", zap.Error(err))
	}

	return nil
}
