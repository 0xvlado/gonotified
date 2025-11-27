package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/gonotified/service/internal/config"
	"github.com/gonotified/service/internal/fcm"
	"github.com/gonotified/service/internal/handler"
	"github.com/gonotified/service/internal/rabbit"
	"github.com/gonotified/service/internal/storage"
)

func main() {
	// Setup logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	logger.Info("starting gonotified service")

	// Load configuration
	cfg := config.Load()

	// Validate FCM credentials
	if cfg.FCM.CredentialsPath == "" {
		logger.Error("GOOGLE_APPLICATION_CREDENTIALS environment variable is required")
		os.Exit(1)
	}

	// Create context for initialization
	ctx := context.Background()

	// Initialize FCM client
	fcmClient, err := fcm.NewClient(ctx, cfg.FCM.CredentialsPath, logger)
	if err != nil {
		logger.Error("failed to initialize FCM client", "error", err)
		os.Exit(1)
	}
	logger.Info("initialized FCM client")

	// Initialize MongoDB repository
	repository, err := storage.NewMongoRepository(
		ctx,
		cfg.MongoDB.URI,
		cfg.MongoDB.Database,
		cfg.MongoDB.Collection,
		logger,
	)
	if err != nil {
		logger.Error("failed to initialize MongoDB repository", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := repository.Close(ctx); err != nil {
			logger.Error("failed to close MongoDB connection", "error", err)
		}
	}()

	// Initialize message handler
	msgHandler := handler.NewMessageHandler(fcmClient, repository, logger)

	// Initialize RabbitMQ consumer
	consumer, err := rabbit.NewConsumer(cfg.RabbitMQ, msgHandler, logger)
	if err != nil {
		logger.Error("failed to initialize RabbitMQ consumer", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := consumer.Close(); err != nil {
			logger.Error("failed to close RabbitMQ connection", "error", err)
		}
	}()

	// Setup signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start consumer in a goroutine
	consumerCtx, cancelConsumer := context.WithCancel(context.Background())
	defer cancelConsumer()

	errChan := make(chan error, 1)
	go func() {
		if err := consumer.Start(consumerCtx); err != nil {
			errChan <- err
		}
	}()

	logger.Info("service started successfully")

	// Wait for shutdown signal or error
	select {
	case sig := <-sigChan:
		logger.Info("received shutdown signal", "signal", sig)
		cancelConsumer()

	case err := <-errChan:
		logger.Error("consumer error", "error", err)
		cancelConsumer()
	}

	logger.Info("shutting down gracefully")
}
