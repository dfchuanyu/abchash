package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"cloud-platform/backend/internal/shared/config"
	"cloud-platform/backend/internal/shared/logger"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

var (
	conn    *amqp.Connection
	channel *amqp.Channel
	mu      sync.Mutex
)

func Init(cfg config.RabbitMQConfig) error {
	url := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
		cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.VHost,
	)

	var err error
	conn, err = amqp.Dial(url)
	if err != nil {
		return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	channel, err = conn.Channel()
	if err != nil {
		return fmt.Errorf("failed to open channel: %w", err)
	}

	logger.Info("RabbitMQ connected", zap.String("host", cfg.Host))
	return nil
}

// DeclareQueue ensures a queue exists
func DeclareQueue(name string) (amqp.Queue, error) {
	mu.Lock()
	defer mu.Unlock()

	return channel.QueueDeclare(
		name,
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,
	)
}

// Publish sends a JSON message to a queue
func Publish(queue string, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	mu.Lock()
	defer mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return channel.PublishWithContext(ctx,
		"",    // default exchange
		queue, // routing key = queue name
		false, // mandatory
		false, // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
			Timestamp:    time.Now(),
		},
	)
}

// PublishToExchange sends a message to a named exchange with routing key
func PublishToExchange(exchange, routingKey string, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	mu.Lock()
	defer mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return channel.PublishWithContext(ctx,
		exchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
			Timestamp:    time.Now(),
		},
	)
}

// DeclareExchange declares a direct exchange
func DeclareExchange(name string) error {
	mu.Lock()
	defer mu.Unlock()

	return channel.ExchangeDeclare(
		name,
		"direct",
		true,  // durable
		false, // auto-delete
		false, // internal
		false, // no-wait
		nil,
	)
}

// ConsumeRaw returns a channel of deliveries for a queue
func ConsumeRaw(queue string) (<-chan amqp.Delivery, error) {
	return channel.Consume(
		queue,
		"",    // consumer tag
		false, // auto-ack (manual ack for reliability)
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,
	)
}

// Consume starts a goroutine that processes messages with a handler function.
// Messages are acked on success; nacked (requeue) on handler error.
func Consume(queue string, handler func(body []byte) error) error {
	if _, err := DeclareQueue(queue); err != nil {
		return fmt.Errorf("declare queue %s: %w", queue, err)
	}

	msgs, err := ConsumeRaw(queue)
	if err != nil {
		return fmt.Errorf("consume %s: %w", queue, err)
	}

	go func() {
		for d := range msgs {
			if err := handler(d.Body); err != nil {
				logger.Error("message handler error",
					zap.String("queue", queue),
					zap.Error(err),
				)
				d.Nack(false, true)
			} else {
				d.Ack(false)
			}
		}
		logger.Warn("consumer channel closed", zap.String("queue", queue))
	}()

	return nil
}

// NewChannel creates a new AMQP channel on the shared connection.
// Callers are responsible for closing the returned channel.
func NewChannel() (*amqp.Channel, error) {
	mu.Lock()
	defer mu.Unlock()
	if conn == nil {
		return nil, fmt.Errorf("rabbitmq connection not initialized")
	}
	return conn.Channel()
}

func Close() error {
	if channel != nil {
		channel.Close()
	}
	if conn != nil {
		return conn.Close()
	}
	return nil
}
