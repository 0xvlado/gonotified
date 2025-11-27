package fcm

import (
	"errors"
	"testing"
)

func TestClassifyError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected ErrorType
	}{
		// Non-retryable errors
		{
			name:     "invalid registration token",
			err:      errors.New("messaging/invalid-registration-token"),
			expected: ErrorTypeNonRetryable,
		},
		{
			name:     "registration token not registered",
			err:      errors.New("messaging/registration-token-not-registered"),
			expected: ErrorTypeNonRetryable,
		},
		{
			name:     "invalid argument",
			err:      errors.New("messaging/invalid-argument"),
			expected: ErrorTypeNonRetryable,
		},
		{
			name:     "authentication error",
			err:      errors.New("messaging/authentication-error"),
			expected: ErrorTypeNonRetryable,
		},
		{
			name:     "INVALID_ARGUMENT status",
			err:      errors.New("INVALID_ARGUMENT: The registration token is not valid"),
			expected: ErrorTypeNonRetryable,
		},
		{
			name:     "UNREGISTERED status",
			err:      errors.New("UNREGISTERED: device token not registered"),
			expected: ErrorTypeNonRetryable,
		},
		{
			name:     "invalid token message",
			err:      errors.New("The registration token is not a valid FCM registration token"),
			expected: ErrorTypeNonRetryable,
		},

		// Retryable errors
		{
			name:     "server unavailable",
			err:      errors.New("messaging/server-unavailable"),
			expected: ErrorTypeRetryable,
		},
		{
			name:     "internal error",
			err:      errors.New("messaging/internal-error"),
			expected: ErrorTypeRetryable,
		},
		{
			name:     "quota exceeded",
			err:      errors.New("messaging/message-rate-exceeded"),
			expected: ErrorTypeRetryable,
		},
		{
			name:     "UNAVAILABLE status",
			err:      errors.New("UNAVAILABLE: service temporarily unavailable"),
			expected: ErrorTypeRetryable,
		},
		{
			name:     "INTERNAL status",
			err:      errors.New("INTERNAL: internal server error"),
			expected: ErrorTypeRetryable,
		},
		{
			name:     "QUOTA_EXCEEDED status",
			err:      errors.New("QUOTA_EXCEEDED: rate limit exceeded"),
			expected: ErrorTypeRetryable,
		},

		// Unknown errors (default to non-retryable)
		{
			name:     "unknown error",
			err:      errors.New("some unknown error"),
			expected: ErrorTypeNonRetryable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ClassifyError(tt.err)
			if result != tt.expected {
				t.Errorf("ClassifyError(%v) = %v, want %v", tt.err, result, tt.expected)
			}
		})
	}
}

func TestWrapError(t *testing.T) {
	tests := []struct {
		name          string
		err           error
		shouldBeNil   bool
		isRetryable   bool
		isNonRetryable bool
	}{
		{
			name:        "nil error",
			err:         nil,
			shouldBeNil: true,
		},
		{
			name:           "retryable error",
			err:            errors.New("messaging/server-unavailable"),
			isRetryable:    true,
			isNonRetryable: false,
		},
		{
			name:           "non-retryable error",
			err:            errors.New("messaging/invalid-registration-token"),
			isRetryable:    false,
			isNonRetryable: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wrapped := WrapError(tt.err)

			if tt.shouldBeNil {
				if wrapped != nil {
					t.Errorf("WrapError(nil) should return nil, got %v", wrapped)
				}
				return
			}

			if tt.isRetryable && !IsRetryable(wrapped) {
				t.Errorf("expected error to be retryable: %v", wrapped)
			}

			if tt.isNonRetryable && !IsNonRetryable(wrapped) {
				t.Errorf("expected error to be non-retryable: %v", wrapped)
			}
		})
	}
}

func TestIsRetryable(t *testing.T) {
	retryableErr := WrapError(errors.New("messaging/server-unavailable"))
	nonRetryableErr := WrapError(errors.New("messaging/invalid-registration-token"))

	if !IsRetryable(retryableErr) {
		t.Error("expected retryable error to be identified as retryable")
	}

	if IsRetryable(nonRetryableErr) {
		t.Error("expected non-retryable error to not be identified as retryable")
	}
}

func TestIsNonRetryable(t *testing.T) {
	retryableErr := WrapError(errors.New("messaging/server-unavailable"))
	nonRetryableErr := WrapError(errors.New("messaging/invalid-registration-token"))

	if IsNonRetryable(retryableErr) {
		t.Error("expected retryable error to not be identified as non-retryable")
	}

	if !IsNonRetryable(nonRetryableErr) {
		t.Error("expected non-retryable error to be identified as non-retryable")
	}
}
