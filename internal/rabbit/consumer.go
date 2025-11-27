package rabbit

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/gonotified/service/internal/config"
	"github.com/gonotified/service/internal/handler"
	amqp "github.com/rabbitmq/amqp091-go"
)

// Consumer handles RabbitMQ message consumption
type Consumer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	handler *handler.MessageHandler
	cfg     config.RabbitMQConfig
	logger  *slog.Logger
}

// NewConsumer creates a new RabbitMQ consumer
func NewConsumer(cfg config.RabbitMQConfig, handler *handler.MessageHandler, logger *slog.Logger) (*Consumer, error) {
	// Connect to RabbitMQ
	conn, err := amqp.Dial(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	// Create channel
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	// Set QoS (prefetch count)
	if err := ch.Qos(cfg.PrefetchCount, 0, false); err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to set QoS: %w", err)
	}

	logger.Info("connected to RabbitMQ",
		"url", cfg.URL,
		"prefetch_count", cfg.PrefetchCount,
	)

	// Setup topology (exchanges, queues, bindings)
	if err := SetupTopology(ch, cfg, logger); err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to setup topology: %w", err)
	}

	return &Consumer{
		conn:    conn,
		channel: ch,
		handler: handler,
		cfg:     cfg,
		logger:  logger,
	}, nil
}

// Start begins consuming messages
func (c *Consumer) Start(ctx context.Context) error {
	// Start consuming
	msgs, err := c.channel.Consume(
		c.cfg.Queue, // queue
		"",          // consumer tag (auto-generated)
		false,       // auto-ack (we use manual ack)
		false,       // exclusive
		false,       // no-local
		false,       // no-wait
		nil,         // args
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	c.logger.Info("started consuming messages", "queue", c.cfg.Queue)

	// Process messages
	for {
		select {
		case <-ctx.Done():
			c.logger.Info("stopping consumer due to context cancellation")
			return ctx.Err()

		case msg, ok := <-msgs:
			if !ok {
				c.logger.Warn("message channel closed")
				return fmt.Errorf("message channel closed")
			}

			c.processMessage(ctx, msg)
		}
	}
}

// processMessage handles a single message
func (c *Consumer) processMessage(ctx context.Context, delivery amqp.Delivery) {
	c.logger.Debug("received message",
		"delivery_tag", delivery.DeliveryTag,
		"routing_key", delivery.RoutingKey,
	)

	// Handle the message
	result := c.handler.Handle(ctx, delivery.Body)

	// Based on the result, ack, nack with requeue, or reject
	switch result.Action {
	case handler.ActionAck:
		if err := delivery.Ack(false); err != nil {
			c.logger.Error("failed to ack message",
				"error", err,
				"delivery_tag", delivery.DeliveryTag,
			)
		} else {
			c.logger.Info("message processed successfully",
				"delivery_tag", delivery.DeliveryTag,
			)
		}

	case handler.ActionNackRequeue:
		if err := delivery.Nack(false, true); err != nil {
			c.logger.Error("failed to nack message with requeue",
				"error", err,
				"delivery_tag", delivery.DeliveryTag,
			)
		} else {
			c.logger.Warn("message requeued for retry",
				"delivery_tag", delivery.DeliveryTag,
				"reason", result.Reason,
			)
		}

	case handler.ActionReject:
		// Reject without requeue - message goes to DLX
		if err := delivery.Nack(false, false); err != nil {
			c.logger.Error("failed to reject message",
				"error", err,
				"delivery_tag", delivery.DeliveryTag,
			)
		} else {
			c.logger.Warn("message rejected and sent to DLX",
				"delivery_tag", delivery.DeliveryTag,
				"reason", result.Reason,
			)
		}
	}
}

// Close closes the consumer connection
func (c *Consumer) Close() error {
	if c.channel != nil {
		if err := c.channel.Close(); err != nil {
			c.logger.Error("failed to close channel", "error", err)
		}
	}

	if c.conn != nil {
		if err := c.conn.Close(); err != nil {
			c.logger.Error("failed to close connection", "error", err)
			return err
		}
	}

	c.logger.Info("closed RabbitMQ connection")
	return nil
}

// ParseMessage parses a JSON message body
func ParseMessage(body []byte) (map[string]interface{}, error) {
	var msg map[string]interface{}
	if err := json.Unmarshal(body, &msg); err != nil {
		return nil, fmt.Errorf("failed to parse message: %w", err)
	}
	return msg, nil
}
