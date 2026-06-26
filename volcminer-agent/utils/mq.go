package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"volcminer-agent/config"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

var (
	mqConn    *amqp.Connection
	mqChannel *amqp.Channel
	mqMu      sync.Mutex

	consumerWG   sync.WaitGroup
	consumerTags []string
	cancelOnce   sync.Once

	wsMode bool
)

// SetWSMode enables WebSocket transport instead of direct AMQP.
func SetWSMode() { wsMode = true }

func InitMQ(cfg config.RabbitMQConfig) error {
	url := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
		cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.VHost,
	)

	var err error
	mqConn, err = amqp.Dial(url)
	if err != nil {
		return fmt.Errorf("connect to RabbitMQ: %w", err)
	}

	mqChannel, err = mqConn.Channel()
	if err != nil {
		return fmt.Errorf("open MQ channel: %w", err)
	}

	config.Logger.Info("RabbitMQ connected", zap.String("host", cfg.Host))
	return nil
}

func DeclareQueue(name string) (amqp.Queue, error) {
	if wsMode {
		return amqp.Queue{Name: name}, nil
	}
	mqMu.Lock()
	defer mqMu.Unlock()
	return mqChannel.QueueDeclare(name, true, false, false, false, nil)
}

var consumerSeq int

func Consume(queue string, handler func(body []byte) error) error {
	if wsMode {
		return wsRegisterConsumer(queue, handler)
	}

	if _, err := DeclareQueue(queue); err != nil {
		return fmt.Errorf("declare queue %s: %w", queue, err)
	}

	consumerSeq++
	tag := fmt.Sprintf("volcminer-%s-%d", queue, consumerSeq)

	msgs, err := mqChannel.Consume(queue, tag, false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume %s: %w", queue, err)
	}

	mqMu.Lock()
	consumerTags = append(consumerTags, tag)
	mqMu.Unlock()

	consumerWG.Add(1)
	go func() {
		defer consumerWG.Done()
		for d := range msgs {
			if err := handler(d.Body); err != nil {
				config.Logger.Error("message handler error",
					zap.String("queue", queue),
					zap.Error(err),
				)
				d.Nack(false, true)
			} else {
				d.Ack(false)
			}
		}
		config.Logger.Info("consumer stopped", zap.String("queue", queue))
	}()

	return nil
}

// CancelConsumers tells the broker to stop delivering messages; in-flight
// handlers keep running until they finish.
func CancelConsumers() {
	if wsMode {
		return
	}
	cancelOnce.Do(func() {
		mqMu.Lock()
		tags := make([]string, len(consumerTags))
		copy(tags, consumerTags)
		mqMu.Unlock()

		for _, tag := range tags {
			if err := mqChannel.Cancel(tag, false); err != nil {
				config.Logger.Error("cancel consumer failed", zap.String("tag", tag), zap.Error(err))
			}
		}
	})
}

// WaitConsumersDone returns a channel that closes when all consumer goroutines
// have exited (all in-flight messages processed).
func WaitConsumersDone() <-chan struct{} {
	ch := make(chan struct{})
	go func() {
		consumerWG.Wait()
		close(ch)
	}()
	return ch
}

func Publish(queue string, payload interface{}) error {
	if wsMode {
		return wsPublish(queue, payload)
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	mqMu.Lock()
	defer mqMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return mqChannel.PublishWithContext(ctx,
		"", queue, false, false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
			Timestamp:    time.Now(),
		},
	)
}

func CloseMQ() {
	if wsMode {
		CloseWS()
		return
	}
	if mqChannel != nil {
		mqChannel.Close()
	}
	if mqConn != nil {
		mqConn.Close()
	}
}
