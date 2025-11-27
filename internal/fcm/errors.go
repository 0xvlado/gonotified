package fcm

import (
	"errors"
	"strings"
)

// Error types for FCM operations
// Based on official Firebase documentation:
// https://firebase.google.com/docs/cloud-messaging/error-codes
var (
	// ErrRetryable indicates a transient error that should be retried
	// Examples: server unavailable, internal errors, quota exceeded (with backoff)
	ErrRetryable = errors.New("retryable FCM error")

	// ErrNonRetryable indicates a permanent error that should not be retried
	// Examples: invalid token, unregistered device, authentication errors
	ErrNonRetryable = errors.New("non-retryable FCM error")
)

// ErrorType represents the classification of an FCM error
type ErrorType int

const (
	ErrorTypeRetryable ErrorType = iota
	ErrorTypeNonRetryable
)

// ClassifyError determines if an FCM error is retryable or not
// Based on Firebase Admin SDK error codes documentation:
// https://firebase.google.com/docs/cloud-messaging/error-codes
func ClassifyError(err error) ErrorType {
	if err == nil {
		return ErrorTypeNonRetryable // shouldn't happen, but safe default
	}

	errMsg := err.Error()

	// Non-retryable errors (permanent failures)
	// These indicate issues with the registration token or message format
	nonRetryableErrors := []string{
		"messaging/invalid-registration-token",
		"messaging/registration-token-not-registered",
		"messaging/invalid-argument",
		"messaging/invalid-recipient",
		"messaging/invalid-payload",
		"messaging/invalid-data-payload-key",
		"messaging/payload-size-limit-exceeded",
		"messaging/invalid-options",
		"messaging/invalid-package-name",
		"messaging/authentication-error",
		"messaging/mismatched-credential",
		"messaging/invalid-apns-credentials",
		"messaging/too-many-topics",
		"INVALID_ARGUMENT",
		"UNREGISTERED",
		"SENDER_ID_MISMATCH",
		"THIRD_PARTY_AUTH_ERROR",
		"invalid registration token",
		"registration token is not a valid",
	}

	for _, nonRetryable := range nonRetryableErrors {
		if strings.Contains(errMsg, nonRetryable) {
			return ErrorTypeNonRetryable
		}
	}

	// Retryable errors (transient failures)
	// These indicate temporary issues that may resolve with retry
	retryableErrors := []string{
		"messaging/server-unavailable",
		"messaging/internal-error",
		"messaging/message-rate-exceeded",
		"messaging/device-message-rate-exceeded",
		"messaging/topics-message-rate-exceeded",
		"UNAVAILABLE",
		"INTERNAL",
		"QUOTA_EXCEEDED",
		"server unavailable",
		"internal error",
		"quota exceeded",
		"rate exceeded",
	}

	for _, retryable := range retryableErrors {
		if strings.Contains(errMsg, retryable) {
			return ErrorTypeRetryable
		}
	}

	// Default to non-retryable for unknown errors to avoid infinite retry loops
	// This is a conservative approach - better to dead-letter unknown errors
	return ErrorTypeNonRetryable
}

// WrapError wraps an FCM error with the appropriate error type
func WrapError(err error) error {
	if err == nil {
		return nil
	}

	if ClassifyError(err) == ErrorTypeRetryable {
		return errors.Join(ErrRetryable, err)
	}
	return errors.Join(ErrNonRetryable, err)
}

// IsRetryable checks if an error is retryable
func IsRetryable(err error) bool {
	return errors.Is(err, ErrRetryable)
}

// IsNonRetryable checks if an error is non-retryable
func IsNonRetryable(err error) bool {
	return errors.Is(err, ErrNonRetryable)
}
