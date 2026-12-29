package event

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/navire-dev/navire-publisher/go/internal/failure"
)

func TestValidateAcceptsCompleteEvent(t *testing.T) {
	event := validEvent()
	event.Priority = PriorityCritical
	event.IdempotencyKey = "deployment-123"
	event.Data = map[string]any{
		"service": "api",
		"attempt": 3,
		"healthy": false,
		"details": nil,
	}
	if err := Validate(event); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestValidateRejectsInvalidFields(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Event)
		field  string
	}{
		{name: "key", mutate: func(event *Event) { event.Key = "Invalid" }, field: "key"},
		{name: "variant", mutate: func(event *Event) { event.Variant = "" }, field: "variant"},
		{name: "priority", mutate: func(event *Event) { event.Priority = "urgent" }, field: "priority"},
		{name: "idempotency key", mutate: func(event *Event) { event.IdempotencyKey = strings.Repeat("x", 129) }, field: "idempotency_key"},
		{name: "timestamp", mutate: func(event *Event) { event.Timestamp = time.Time{} }, field: "timestamp"},
		{name: "data", mutate: func(event *Event) { event.Data = nil }, field: "data"},
		{name: "nested data", mutate: func(event *Event) { event.Data["nested"] = map[string]any{"value": true} }, field: `data["nested"]`},
		{name: "non-finite data", mutate: func(event *Event) { event.Data["number"] = math.Inf(1) }, field: `data["number"]`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			event := validEvent()
			test.mutate(&event)
			err := Validate(event)
			if !errors.Is(err, failure.ErrInvalidEvent) {
				t.Fatalf("Validate() error = %v, want ErrInvalidEvent", err)
			}
			var validationErr *failure.ValidationError
			if !errors.As(err, &validationErr) || validationErr.Field != test.field {
				t.Fatalf("validation error = %#v, want field %q", validationErr, test.field)
			}
		})
	}
}

func validEvent() Event {
	return Event{
		Key:       "fake_cicd",
		Variant:   "deployment_failed",
		Timestamp: time.Date(2026, time.December, 7, 12, 0, 0, 123, time.UTC),
		Data:      map[string]any{"service": "example-api"},
	}
}
