package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/gonotified/service/internal/fcm"
	"github.com/gonotified/service/internal/models"
	"github.com/gonotified/service/internal/storage"
	"github.com/google/uuid"
)

// Action represents what to do with a message after processing
type Action int

const (
	ActionAck          Action = iota // Successfully processed
	ActionNackRequeue                // Retryable error - requeue
	ActionReject                     // Non-retryable error - send to DLX
)

// Result represents the outcome of message processing
type Result struct {
	Action Action
	Reason string
}

// MessageHandler orchestrates message processing
type MessageHandler struct {
	fcmClient  *fcm.Client
	repository storage.Repository
	logger     *slog.Logger
}

// NewMessageHandler creates a new message handler
func NewMessageHandler(fcmClient *fcm.Client, repository storage.Repository, logger *slog.Logger) *MessageHandler {
	return &MessageHandler{
		fcmClient:  fcmClient,
		repository: repository,
		logger:     logger,
	}
}

// Handle processes a message from RabbitMQ
// Flow: Parse -> Save to MongoDB -> Send via FCM -> Update MongoDB
func (h *MessageHandler) Handle(ctx context.Context, body []byte) Result {
	// Parse message
	msg, err := h.parseMessage(body)
	if err != nil {
		h.logger.Error("failed to parse message", "error", err)
		// Invalid message format - don't retry
		return Result{
			Action: ActionReject,
			Reason: fmt.Sprintf("invalid message format: %v", err),
		}
	}

	// Validate required fields
	if msg.DeviceToken == "" {
		h.logger.Error("missing device token", "message_id", msg.ID)
		return Result{
			Action: ActionReject,
			Reason: "missing device token",
		}
	}

	// Save to MongoDB
	msg.Status = models.StatusPending
	if err := h.repository.Save(ctx, msg); err != nil {
		h.logger.Error("failed to save message to database",
			"error", err,
			"message_id", msg.ID,
		)
		// Database error - retry
		return Result{
			Action: ActionNackRequeue,
			Reason: fmt.Sprintf("database error: %v", err),
		}
	}

	// Send via FCM
	if err := h.fcmClient.SendNotification(ctx, msg); err != nil {
		h.logger.Error("failed to send FCM notification",
			"error", err,
			"message_id", msg.ID,
		)

		// Update message status to failed
		now := time.Now()
		msg.Status = models.StatusFailed
		msg.SentAt = &now
		msg.ErrorMsg = err.Error()

		if updateErr := h.repository.Update(ctx, msg); updateErr != nil {
			h.logger.Error("failed to update message status",
				"error", updateErr,
				"message_id", msg.ID,
			)
		}

		// Check if error is retryable
		if fcm.IsRetryable(err) {
			h.logger.Warn("FCM error is retryable",
				"message_id", msg.ID,
				"error", err,
			)
			return Result{
				Action: ActionNackRequeue,
				Reason: fmt.Sprintf("retryable FCM error: %v", err),
			}
		}

		// Non-retryable error - send to DLX
		h.logger.Warn("FCM error is non-retryable",
			"message_id", msg.ID,
			"error", err,
		)
		return Result{
			Action: ActionReject,
			Reason: fmt.Sprintf("non-retryable FCM error: %v", err),
		}
	}

	// Update message status to sent
	now := time.Now()
	msg.Status = models.StatusSent
	msg.SentAt = &now

	if err := h.repository.Update(ctx, msg); err != nil {
		h.logger.Error("failed to update message status",
			"error", err,
			"message_id", msg.ID,
		)
		// Message was sent successfully, so we still ack
		// The status update failure is not critical
	}

	h.logger.Info("successfully processed message", "message_id", msg.ID)
	return Result{
		Action: ActionAck,
		Reason: "success",
	}
}

// parseMessage converts JSON body to NotificationMessage
func (h *MessageHandler) parseMessage(body []byte) (*models.NotificationMessage, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	msg := &models.NotificationMessage{
		ID:         uuid.New().String(),
		ReceivedAt: time.Now(),
	}

	// Extract device token
	if token, ok := raw["device_token"].(string); ok {
		msg.DeviceToken = token
	}

	// Extract title
	if title, ok := raw["title"].(string); ok {
		msg.Title = title
	}

	// Extract body
	if body, ok := raw["body"].(string); ok {
		msg.Body = body
	}

	// Extract custom data
	if data, ok := raw["data"].(map[string]interface{}); ok {
		msg.Data = make(map[string]string)
		for k, v := range data {
			if strVal, ok := v.(string); ok {
				msg.Data[k] = strVal
			}
		}
	}

	return msg, nil
}
