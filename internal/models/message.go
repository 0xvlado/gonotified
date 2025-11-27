package models

import "time"

// NotificationMessage represents a push notification message
// that flows through the system: RabbitMQ -> MongoDB -> FCM
type NotificationMessage struct {
	ID          string            `json:"id" bson:"_id"`
	DeviceToken string            `json:"device_token" bson:"device_token"`
	Title       string            `json:"title" bson:"title"`
	Body        string            `json:"body" bson:"body"`
	Data        map[string]string `json:"data,omitempty" bson:"data,omitempty"`
	ReceivedAt  time.Time         `json:"received_at" bson:"received_at"`
	SentAt      *time.Time        `json:"sent_at,omitempty" bson:"sent_at,omitempty"`
	Status      string            `json:"status" bson:"status"` // pending, sent, failed
	ErrorMsg    string            `json:"error_msg,omitempty" bson:"error_msg,omitempty"`
}

// Status constants
const (
	StatusPending = "pending"
	StatusSent    = "sent"
	StatusFailed  = "failed"
)
