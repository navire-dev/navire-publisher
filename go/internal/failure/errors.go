// Package failure defines errors shared across publisher responsibilities.
package failure

import (
	"errors"
	"fmt"
	"time"
)

var (
	// ErrInvalidConfig identifies invalid Publisher configuration.
	ErrInvalidConfig = errors.New("invalid publisher configuration")
	// ErrInvalidEvent identifies an event rejected before publication.
	ErrInvalidEvent = errors.New("invalid event")
)

// FieldError describes one field rejected by Navire.
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ValidationError identifies an invalid public Event field.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// Unwrap allows errors.Is(err, ErrInvalidEvent).
func (e *ValidationError) Unwrap() error { return ErrInvalidEvent }

// ResponseError describes a non-success response returned by Navire.
type ResponseError struct {
	StatusCode int
	Code       string
	Message    string
	Fields     []FieldError
	RetryAfter time.Duration
}

func (e *ResponseError) Error() string {
	if e.Code != "" && e.Message != "" {
		return fmt.Sprintf("Navire returned HTTP %d (%s): %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("Navire returned HTTP %d", e.StatusCode)
}

// PublishError describes a publication that did not succeed.
type PublishError struct {
	Attempts int
	Err      error
}

func (e *PublishError) Error() string {
	return fmt.Sprintf("publish event after %d attempt(s): %v", e.Attempts, e.Err)
}

// Unwrap exposes the transport, context, or response error that ended publication.
func (e *PublishError) Unwrap() error { return e.Err }
