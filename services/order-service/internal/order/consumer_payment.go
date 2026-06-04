package order

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Konstanta exchange payment — terpisah dari exchange orders
const paymentExchangeName = "payments"
const eventPaymentCompleted = "payment.completed"

type PaymentCompletedEvent struct {
	OrderID string `json:"orderId"`
	Status  string `json:"status"`
}

type PaymentConsumer struct {
	conn *amqp.Connection
	repo *Repository
}

func NewPaymentConsumer(
	conn *amqp.Connection,
	repo *Repository,
) (*PaymentConsumer, error) {
	c := &PaymentConsumer{conn: conn, repo: repo}

	if err := c.setup(); err != nil {
		return nil, err
	}

	return c, nil
}

func (c *PaymentConsumer) setup() error {
	ch, err := c.conn.Channel()
	if err != nil {
		return fmt.Errorf("failed to open channel: %w", err)
	}
	defer ch.Close()

	// Declare exchange payments
	if err := ch.ExchangeDeclare(
		paymentExchangeName,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	// Declare queue
	queue, err := ch.QueueDeclare(
		eventPaymentCompleted,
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
		eventPaymentCompleted,
		paymentExchangeName,
		false,
		nil,
	)
}

func (c *PaymentConsumer) Start() {
	ch, err := c.conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open channel: %v", err)
	}

	msgs, err := ch.Consume(
		eventPaymentCompleted,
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

	log.Println("💳 Order service listening for payment.completed events...")

	go func() {
		for msg := range msgs {
			if err := c.handlePaymentCompleted(msg); err != nil {
				log.Printf("❌ Failed to process payment.completed: %v", err)
				msg.Nack(false, true)
			} else {
				msg.Ack(false)
			}
		}
	}()
}

func (c *PaymentConsumer) handlePaymentCompleted(msg amqp.Delivery) error {
	var event PaymentCompletedEvent
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		return fmt.Errorf("failed to unmarshal event: %w", err)
	}

	log.Printf("💳 Processing payment.completed for order: %s (status: %s)",
		event.OrderID, event.Status)

	ctx := context.Background()

	// Map payment status ke order status
	var orderStatus OrderStatus
	switch event.Status {
	case "PAID":
		orderStatus = StatusPaid
	case "FAILED":
		orderStatus = StatusFailed
	default:
		return fmt.Errorf("unknown payment status: %s", event.Status)
	}

	if err := c.repo.UpdateOrderStatus(ctx, event.OrderID, orderStatus); err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	log.Printf("✅ Order %s status updated to %s", event.OrderID, orderStatus)
	return nil
}