package config

import (
	"os"
)

// Config holds all configuration for the service
type Config struct {
	RabbitMQ RabbitMQConfig
	MongoDB  MongoDBConfig
	FCM      FCMConfig
	LogLevel string
}

// RabbitMQConfig holds RabbitMQ connection settings
type RabbitMQConfig struct {
	URL              string
	Exchange         string
	ExchangeType     string
	Queue            string
	RoutingKey       string
	DLXExchange      string
	DLXQueue         string
	PrefetchCount    int
}

// MongoDBConfig holds MongoDB connection settings
type MongoDBConfig struct {
	URI        string
	Database   string
	Collection string
}

// FCMConfig holds Firebase Cloud Messaging settings
type FCMConfig struct {
	CredentialsPath string
}

// Load reads configuration from environment variables with sensible defaults
func Load() *Config {
	return &Config{
		RabbitMQ: RabbitMQConfig{
			URL:           getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
			Exchange:      getEnv("RABBITMQ_EXCHANGE", "notifications.topic"),
			ExchangeType:  getEnv("RABBITMQ_EXCHANGE_TYPE", "topic"),
			Queue:         getEnv("RABBITMQ_QUEUE", "notifications.queue"),
			RoutingKey:    getEnv("RABBITMQ_ROUTING_KEY", "notification.#"),
			DLXExchange:   getEnv("RABBITMQ_DLX_EXCHANGE", "notifications.dlx"),
			DLXQueue:      getEnv("RABBITMQ_DLX_QUEUE", "notifications.dlq"),
			PrefetchCount: 10,
		},
		MongoDB: MongoDBConfig{
			URI:        getEnv("MONGO_URI", "mongodb://localhost:27017"),
			Database:   getEnv("MONGO_DATABASE", "gonotified"),
			Collection: getEnv("MONGO_COLLECTION", "notifications"),
		},
		FCM: FCMConfig{
			CredentialsPath: getEnv("GOOGLE_APPLICATION_CREDENTIALS", ""),
		},
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
