package storage

import (
	"context"

	"github.com/gonotified/service/internal/models"
)

// Repository defines the interface for message persistence
type Repository interface {
	// Save persists a notification message
	Save(ctx context.Context, msg *models.NotificationMessage) error

	// Update updates an existing notification message
	Update(ctx context.Context, msg *models.NotificationMessage) error

	// Close closes the repository connection
	Close(ctx context.Context) error
}
