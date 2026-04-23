package mq

import (
	"context"
	"fmt"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
)

var _ IQueue = (*RabbitmqQueue)(nil)

type RabbitmqQueue struct {
	context context.Context
	conn    *amqp.Connection
	ch      *amqp.Channel
}

func NewRabbitmqQueue(ctx context.Context, brokerUrl string) (*RabbitmqQueue, error) {
	conn, err := amqp.Dial(brokerUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	return &RabbitmqQueue{
		context: ctx,
		conn:    conn,
		ch:      ch,
	}, nil
}

func (r *RabbitmqQueue) Close() error {
	slog.Debug("shutting down RabbitMQ connection...")

	if err := r.ch.Close(); err != nil {
		_ = r.conn.Close()
		return err
	}

	return r.conn.Close()
}

func (r *RabbitmqQueue) DeclareQueue(name string) error {
	_, err := r.ch.QueueDeclare(name, true, false, false, false, nil)
	return err
}

// DeleteQueue implements [IQueue].
func (r *RabbitmqQueue) DeleteQueue(name string) error {
	_, err := r.ch.QueueDelete(name, true, true, false)
	return err
}

func (r *RabbitmqQueue) Publish(queue string, msg *Message) error {
	headers := amqp.Table{}
	for k, v := range msg.Headers {
		headers[k] = v
	}

	slog.Debug(fmt.Sprintf("Enqueuing %v", msg.Payload))

	return r.ch.PublishWithContext(r.context, "", queue, false, false, amqp.Publishing{
		ContentType: "text/plain",
		Body:        []byte(msg.Payload),
		Headers:     headers,
	})
}
