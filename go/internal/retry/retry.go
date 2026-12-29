// Package retry implements context-aware exponential retry delays.
package retry

import (
	"context"
	"time"
)

// Policy calculates bounded retry delays.
type Policy struct {
	InitialWait time.Duration
	MaxWait     time.Duration
}

// Delay returns the delay after the given failed attempt, starting at one.
func (p Policy) Delay(failedAttempt int) time.Duration {
	if failedAttempt <= 1 {
		return p.InitialWait
	}
	delay := p.InitialWait
	for step := 1; step < failedAttempt; step++ {
		if delay >= p.MaxWait || delay > p.MaxWait/2 {
			return p.MaxWait
		}
		delay *= 2
	}
	return min(delay, p.MaxWait)
}

// Cap limits a server-provided delay to the configured maximum.
func (p Policy) Cap(delay time.Duration) time.Duration {
	if delay < 0 {
		return 0
	}
	return min(delay, p.MaxWait)
}

// Wait waits for a retry delay or returns the context error.
func Wait(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
