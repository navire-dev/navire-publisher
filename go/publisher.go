// Package navire publishes operational events to a Navire instance.
package navire

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	publisherconfig "github.com/navire-dev/navire-publisher/go/internal/config"
	eventcontract "github.com/navire-dev/navire-publisher/go/internal/event"
	"github.com/navire-dev/navire-publisher/go/internal/failure"
	"github.com/navire-dev/navire-publisher/go/internal/retry"
	"github.com/navire-dev/navire-publisher/go/internal/sender"
)

// BackoffStrategy identifies how the delay between publication attempts grows.
type BackoffStrategy = publisherconfig.BackoffStrategy

const (
	// BackoffExponential doubles the retry delay after each failed attempt.
	BackoffExponential = publisherconfig.BackoffExponential
)

// RetryConfig configures retries for transient publication failures.
type RetryConfig = publisherconfig.RetryConfig

// Config configures a Publisher connection and its transport behavior.
type Config = publisherconfig.Config

// Priority is an optional event-processing priority override.
type Priority = eventcontract.Priority

const (
	PriorityLow      = eventcontract.PriorityLow
	PriorityNormal   = eventcontract.PriorityNormal
	PriorityHigh     = eventcontract.PriorityHigh
	PriorityCritical = eventcontract.PriorityCritical
)

// Event is the payload submitted to Navire.
type Event = eventcontract.Event

// FieldError describes one field rejected by Navire.
type FieldError = failure.FieldError

// ValidationError identifies an invalid public Event field.
type ValidationError = failure.ValidationError

// ResponseError describes a non-success response returned by Navire.
type ResponseError = failure.ResponseError

// PublishError describes a publication that did not succeed.
type PublishError = failure.PublishError

var (
	// ErrInvalidConfig identifies invalid Publisher configuration.
	ErrInvalidConfig = failure.ErrInvalidConfig
	// ErrInvalidEvent identifies an event rejected before publication.
	ErrInvalidEvent = failure.ErrInvalidEvent
)

// Publisher publishes events to one Navire instance and is safe for concurrent use.
type Publisher struct {
	timeout     time.Duration
	maxAttempts int
	retry       retry.Policy
	sender      *sender.Sender
}

// New creates a Publisher using the provided connection and transport configuration.
func New(config Config) (*Publisher, error) {
	return newPublisher(config, &http.Client{})
}

func newPublisher(config Config, client sender.Client) (*Publisher, error) {
	normalized, err := publisherconfig.Normalize(config)
	if err != nil {
		return nil, err
	}
	return &Publisher{
		timeout:     normalized.Timeout,
		maxAttempts: normalized.Retry.MaxAttempts,
		retry: retry.Policy{
			InitialWait: normalized.Retry.InitialWait,
			MaxWait:     normalized.Retry.MaxWait,
		},
		sender: sender.New(client, normalized.Endpoint),
	}, nil
}

// Send validates and publishes an event.
func (p *Publisher) Send(ctx context.Context, event Event) error {
	if ctx == nil {
		return &failure.PublishError{Attempts: 0, Err: errors.New("context is nil")}
	}
	if err := ctx.Err(); err != nil {
		return &failure.PublishError{Attempts: 0, Err: err}
	}
	if err := eventcontract.Validate(event); err != nil {
		return err
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return &failure.PublishError{Attempts: 0, Err: fmt.Errorf("encode event: %w", err)}
	}

	for attempt := 1; attempt <= p.maxAttempts; attempt++ {
		err = p.sendAttempt(ctx, payload)
		if err == nil {
			return nil
		}
		if contextErr := ctx.Err(); contextErr != nil {
			return &failure.PublishError{Attempts: attempt, Err: contextErr}
		}
		if attempt == p.maxAttempts || !retryable(err) {
			return &failure.PublishError{Attempts: attempt, Err: publicError(err)}
		}
		delay := p.retry.Delay(attempt)
		var responseErr *sender.Error
		if errors.As(err, &responseErr) && responseErr.RetryAfter > 0 {
			delay = p.retry.Cap(responseErr.RetryAfter)
		}
		if waitErr := retry.Wait(ctx, delay); waitErr != nil {
			return &failure.PublishError{Attempts: attempt, Err: waitErr}
		}
	}
	return &failure.PublishError{Attempts: p.maxAttempts, Err: publicError(err)}
}

func (p *Publisher) sendAttempt(ctx context.Context, payload []byte) error {
	attemptCtx := ctx
	cancel := func() {}
	if p.timeout > 0 {
		attemptCtx, cancel = context.WithTimeout(ctx, p.timeout)
	}
	defer cancel()
	return p.sender.Send(attemptCtx, payload)
}

func retryable(err error) bool {
	var responseErr *sender.Error
	if errors.As(err, &responseErr) {
		return responseErr.StatusCode == http.StatusRequestTimeout ||
			responseErr.StatusCode == http.StatusTooEarly ||
			responseErr.StatusCode == http.StatusTooManyRequests ||
			responseErr.StatusCode >= http.StatusInternalServerError
	}
	return !errors.Is(err, context.Canceled)
}

func publicError(err error) error {
	var responseErr *sender.Error
	if !errors.As(err, &responseErr) {
		return err
	}
	fields := make([]failure.FieldError, len(responseErr.Fields))
	for index, field := range responseErr.Fields {
		fields[index] = failure.FieldError(field)
	}
	return &failure.ResponseError{
		StatusCode: responseErr.StatusCode,
		Code:       responseErr.Code,
		Message:    responseErr.Message,
		Fields:     fields,
		RetryAfter: responseErr.RetryAfter,
	}
}
