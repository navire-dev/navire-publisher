package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPolicyDelayUsesBoundedExponentialBackoff(t *testing.T) {
	policy := Policy{InitialWait: 5 * time.Second, MaxWait: 12 * time.Second}
	wants := []time.Duration{5 * time.Second, 10 * time.Second, 12 * time.Second, 12 * time.Second}
	for index, want := range wants {
		if got := policy.Delay(index + 1); got != want {
			t.Fatalf("Delay(%d) = %s, want %s", index+1, got, want)
		}
	}
}

func TestWaitStopsWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Wait(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("Wait() error = %v, want context.Canceled", err)
	}
}
