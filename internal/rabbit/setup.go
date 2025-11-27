package rabbit

import (
	"fmt"
	"log/slog"

	"github.com/gonotified/service/internal/config"
	amqp "github.com/rabbitmq/amqp091-go"
)

// SetupTopology declares exchanges, queues, and bindings
// This follows RabbitMQ best practices for DLX configuration
// Reference: https://www.rabbitmq.com/docs/dlx
func SetupTopology(ch *amqp.Channel, cfg config.RabbitMQConfig, logger *slog.Logger) error {
	// Declare DLX exchange first (fanout - all dead letters go to DLQ)
	if err := ch.ExchangeDeclare(
		cfg.DLXExchange, // name
		"fanout",        // type
		true,            // durable
		false,           // auto-deleted
		false,           // internal
		false,           // no-wait
		nil,             // arguments
	); err != nil {
		return fmt.Errorf("failed to declare DLX exchange: %w", err)
	}
	logger.Info("declared DLX exchange", "exchange", cfg.DLXExchange)

	// Declare DLX queue (dead letter queue)
	if _, err := ch.QueueDeclare(
		cfg.DLXQueue, // name
		true,         // durable
		false,        // delete when unused
		false,        // exclusive
		false,        // no-wait
		nil,          // arguments
	); err != nil {
		return fmt.Errorf("failed to declare DLX queue: %w", err)
	}
	logger.Info("declared DLX queue", "queue", cfg.DLXQueue)

	// Bind DLX queue to DLX exchange
	if err := ch.QueueBind(
		cfg.DLXQueue,    // queue name
		"",              // routing key (empty for fanout)
		cfg.DLXExchange, // exchange
		false,           // no-wait
		nil,             // arguments
	); err != nil {
		return fmt.Errorf("failed to bind DLX queue: %w", err)
	}
	logger.Info("bound DLX queue to DLX exchange")

	// Declare main exchange
	if err := ch.ExchangeDeclare(
		cfg.Exchange,     // name
		cfg.ExchangeType, // type (topic, direct, fanout, etc.)
		true,             // durable
		false,            // auto-deleted
		false,            // internal
		false,            // no-wait
		nil,              // arguments
	); err != nil {
		return fmt.Errorf("failed to declare main exchange: %w", err)
	}
	logger.Info("declared main exchange", "exchange", cfg.Exchange, "type", cfg.ExchangeType)

	// Declare main queue with DLX configuration
	// Messages rejected with requeue=false will be sent to DLX
	args := amqp.Table{
		"x-dead-letter-exchange": cfg.DLXExchange,
	}

	if _, err := ch.QueueDeclare(
		cfg.Queue, // name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		args,      // arguments (DLX config)
	); err != nil {
		return fmt.Errorf("failed to declare main queue: %w", err)
	}
	logger.Info("declared main queue with DLX",
		"queue", cfg.Queue,
		"dlx_exchange", cfg.DLXExchange,
	)

	// Bind main queue to main exchange
	if err := ch.QueueBind(
		cfg.Queue,      // queue name
		cfg.RoutingKey, // routing key
		cfg.Exchange,   // exchange
		false,          // no-wait
		nil,            // arguments
	); err != nil {
		return fmt.Errorf("failed to bind main queue: %w", err)
	}
	logger.Info("bound main queue to main exchange",
		"queue", cfg.Queue,
		"exchange", cfg.Exchange,
		"routing_key", cfg.RoutingKey,
	)

	return nil
}
