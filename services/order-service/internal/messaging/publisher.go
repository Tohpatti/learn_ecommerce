package messaging

import (
	"context"
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Publisher struct {
	url string
}

func NewPublisher(url string) (*Publisher, error) {
	p := &Publisher{url: url}

	// Setup exchange saat publisher dibuat
	if err := p.setupExchange(); err != nil {
		return nil, err
	}

	return p, nil
}

func (p *Publisher) setupExchange() error {
	conn, err := amqp.Dial(p.url)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("failed to open channel: %w", err)
	}
	defer ch.Close()

	// Declare exchange — idempotent, aman dipanggil berkali-kali
	return ch.ExchangeDeclare(
		ExchangeName, // name
		"direct",     // type
		true,         // durable — survive broker restart
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // args
	)
}

func (p *Publisher) Publish(ctx context.Context, routingKey string, payload any) error {
	// Buat connection fresh setiap publish
	conn, err := amqp.Dial(p.url)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("failed to open channel: %w", err)
	}
	defer ch.Close()

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	return ch.PublishWithContext(ctx,
		ExchangeName, // exchange
		routingKey,   // routing key
		false,        // mandatory
		false,        // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent, // pesan tidak hilang saat broker restart
		},
	)
}
