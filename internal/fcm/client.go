package fcm

import (
	"context"
	"fmt"
	"log/slog"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"github.com/gonotified/service/internal/models"
	"google.golang.org/api/option"
)

// Client wraps Firebase Cloud Messaging client
type Client struct {
	client *messaging.Client
	logger *slog.Logger
}

// NewClient creates a new FCM client
// credentialsPath should point to a Firebase service account JSON file
func NewClient(ctx context.Context, credentialsPath string, logger *slog.Logger) (*Client, error) {
	if credentialsPath == "" {
		return nil, fmt.Errorf("FCM credentials path is required")
	}

	opt := option.WithCredentialsFile(credentialsPath)
	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Firebase app: %w", err)
	}

	client, err := app.Messaging(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get messaging client: %w", err)
	}

	return &Client{
		client: client,
		logger: logger,
	}, nil
}

// SendNotification sends a push notification via FCM
// Returns a wrapped error that indicates if the error is retryable or not
func (c *Client) SendNotification(ctx context.Context, msg *models.NotificationMessage) error {
	if msg.DeviceToken == "" {
		return WrapError(fmt.Errorf("device token is required"))
	}

	// Build FCM message
	fcmMsg := &messaging.Message{
		Token: msg.DeviceToken,
		Notification: &messaging.Notification{
			Title: msg.Title,
			Body:  msg.Body,
		},
	}

	// Add custom data if present
	if len(msg.Data) > 0 {
		fcmMsg.Data = msg.Data
	}

	// Send the message
	messageID, err := c.client.Send(ctx, fcmMsg)
	if err != nil {
		c.logger.Error("failed to send FCM notification",
			"error", err,
			"message_id", msg.ID,
			"error_type", ClassifyError(err),
		)
		return WrapError(err)
	}

	c.logger.Info("successfully sent FCM notification",
		"message_id", msg.ID,
		"fcm_message_id", messageID,
	)

	return nil
}
