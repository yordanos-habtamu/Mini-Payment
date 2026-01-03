package queue

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const queueName = "payment-processing"

type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func Connect(url string) (*RabbitMQ, error) {
	var conn *amqp.Connection
	var err error

	for i := 0; i < 10; i++ {
		conn, err = amqp.Dial(url)
		if err == nil {
			break
		}
		backoff := time.Duration(math.Pow(2, float64(i))) * time.Second
		if backoff > 30*time.Second {
			backoff = 30 * time.Second
		}
		slog.Warn(fmt.Sprintf("failed to connect to rabbitmq, retrying in %v...", backoff), "error", err)
		time.Sleep(backoff)
	}
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	_, err = ch.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		return nil, err
	}

	err = ch.Qos(5, 0, false) // prefetch 5
	if err != nil {
		return nil, err
	}

	return &RabbitMQ{conn: conn, channel: ch}, nil
}

func (r *RabbitMQ) Publish(ctx context.Context, paymentID string) error {
	body := []byte(`{"payment_id":"` + paymentID + `"}`)
	fmt.Println("Publishing message to RabbitMQ:", string(body))
	err := r.channel.PublishWithContext(ctx, "", queueName, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent, // Make message persistent
		ContentType:  "application/json",
		Body:         body,
	})
	if err != nil {
		fmt.Println("Failed to publish message:", err)
	} else {
		fmt.Println("Message published successfully for payment_id:", paymentID)
	}
	return err
}

func (r *RabbitMQ) Consume() (<-chan amqp.Delivery, error) {
	return r.channel.Consume(queueName, "", false, false, false, false, nil)
}

func (r *RabbitMQ) Close() {
	r.channel.Close()
	r.conn.Close()
}
