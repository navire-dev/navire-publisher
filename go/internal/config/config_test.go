package config

import (
	"errors"
	"testing"
	"time"

	"github.com/navire-dev/navire-publisher/go/internal/failure"
)

func TestNormalizeAppliesDefaults(t *testing.T) {
	config, err := Normalize(Config{BaseURL: "https://navire.example.com/"})
	if err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}
	if config.Timeout != defaultTimeout {
		t.Fatalf("timeout = %s, want %s", config.Timeout, defaultTimeout)
	}
	if config.Retry.MaxAttempts != 1 {
		t.Fatalf("max attempts = %d, want 1", config.Retry.MaxAttempts)
	}
}

func TestNormalizeRejectsInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		config Config
	}{
		{name: "missing URL", config: Config{}},
		{name: "relative URL", config: Config{BaseURL: "navire.example.com"}},
		{name: "URL credentials", config: Config{BaseURL: "https://user:secret@navire.example.com"}},
		{name: "negative timeout", config: Config{BaseURL: "https://navire.example.com", Timeout: -time.Second}},
		{name: "one retry attempt", config: Config{BaseURL: "https://navire.example.com", Retry: RetryConfig{Enabled: true, MaxAttempts: 1}}},
		{name: "unknown backoff", config: Config{BaseURL: "https://navire.example.com", Retry: RetryConfig{Enabled: true, Backoff: "random"}}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Normalize(test.config)
			if !errors.Is(err, failure.ErrInvalidConfig) {
				t.Fatalf("Normalize() error = %v, want ErrInvalidConfig", err)
			}
		})
	}
}

func TestEventEndpointPreservesBasePath(t *testing.T) {
	got, err := eventEndpoint("https://navire.example.com/root/")
	if err != nil {
		t.Fatalf("eventEndpoint() error = %v", err)
	}
	if want := "https://navire.example.com/root/api/v1/events"; got != want {
		t.Fatalf("eventEndpoint() = %q, want %q", got, want)
	}
}
