// Package event owns the public event contract and its transport validation.
package event

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/navire-dev/navire-publisher/go/internal/failure"
)

const (
	maxKeyLength       = 50
	maxVariantLength   = 80
	maxIdempotencyKey  = 128
	maxDataKeys        = 64
	maxDataKeyLength   = 64
	maxDataValueLength = 4096
)

var (
	keyPattern        = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	identifierPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
)

// Priority is an optional event-processing priority override.
type Priority string

const (
	PriorityLow      Priority = "low"
	PriorityNormal   Priority = "normal"
	PriorityHigh     Priority = "high"
	PriorityCritical Priority = "critical"
)

// Event is the payload submitted to Navire.
type Event struct {
	Key            string         `json:"key"`
	Variant        string         `json:"variant"`
	Priority       Priority       `json:"priority,omitempty"`
	IdempotencyKey string         `json:"idempotency_key,omitempty"`
	Timestamp      time.Time      `json:"timestamp"`
	Data           map[string]any `json:"data"`
}

// Validate checks the Navire event transport contract.
func Validate(event Event) error {
	if !keyPattern.MatchString(event.Key) || utf8.RuneCountInString(event.Key) > maxKeyLength {
		return invalidField("key", "must contain 1 to 50 lowercase letters, digits, '-' or '_' and start with a letter or digit")
	}
	if !identifierPattern.MatchString(event.Variant) || utf8.RuneCountInString(event.Variant) > maxVariantLength {
		return invalidField("variant", "must contain 1 to 80 letters, digits, '.', '_' or '-' and start with a letter or digit")
	}
	if err := validatePriority(event.Priority); err != nil {
		return err
	}
	if utf8.RuneCountInString(event.IdempotencyKey) > maxIdempotencyKey {
		return invalidField("idempotency_key", "must not exceed 128 characters")
	}
	if event.Timestamp.IsZero() {
		return invalidField("timestamp", "is required")
	}
	if event.Data == nil {
		return invalidField("data", "is required")
	}
	return validateData(event.Data)
}

func validatePriority(priority Priority) error {
	switch priority {
	case "", PriorityLow, PriorityNormal, PriorityHigh, PriorityCritical:
		return nil
	default:
		return invalidField("priority", "must be low, normal, high, or critical")
	}
}

func validateData(data map[string]any) error {
	if len(data) > maxDataKeys {
		return invalidField("data", "must not contain more than 64 keys")
	}
	for key, value := range data {
		field := fmt.Sprintf("data[%q]", key)
		if !identifierPattern.MatchString(key) || utf8.RuneCountInString(key) > maxDataKeyLength {
			return invalidField(field, "key must contain 1 to 64 letters, digits, '.', '_' or '-' and start with a letter or digit")
		}
		if err := validateDataValue(field, value); err != nil {
			return err
		}
	}
	return nil
}

func validateDataValue(field string, value any) error {
	if value == nil {
		return nil
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.String:
		text := reflected.String()
		if !utf8.ValidString(text) {
			return invalidField(field, "must be valid UTF-8")
		}
		if utf8.RuneCountInString(text) > maxDataValueLength {
			return invalidField(field, "must not exceed 4096 characters")
		}
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		if isNonFinite(reflected) {
			return invalidField(field, "must be a finite number")
		}
	default:
		if _, ok := value.(json.Number); !ok {
			return invalidField(field, "must be a string, number, boolean, or null")
		}
	}
	return nil
}

func isNonFinite(value reflect.Value) bool {
	if value.Kind() != reflect.Float32 && value.Kind() != reflect.Float64 {
		return false
	}
	number := value.Float()
	return math.IsInf(number, 0) || math.IsNaN(number)
}

func invalidField(field, message string) error {
	return &failure.ValidationError{Field: field, Message: message}
}
