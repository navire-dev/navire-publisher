# Navire Publisher for Go

A lightweight, standard-library Go client for publishing operational events to [Navire](https://navire.dev).

## Features

- Small, idiomatic public API.
- Context-aware publication and cancellation.
- Configurable per-attempt HTTP timeout.
- Optional bounded exponential retries.
- Structured validation and HTTP response errors.
- Concurrent-safe publisher instances.
- No external dependencies.

Producer authentication is not part of the current public API. It will be added after the Navire event-ingestion authentication protocol is defined.

## Installation

The module is currently distributed from the private NexaCloud forge:

```sh
go get github.com/navire-dev/navire-publisher/go
```


## Quick Start

```go
package main

import (
    "context"
    "log"
    "time"

    navire "github.com/navire-dev/navire-publisher/go"
)

func main() {
    publisher, err := navire.New(navire.Config{
        BaseURL: "https://navire.example.com",
    })
    if err != nil {
        log.Fatal(err)
    }

    err = publisher.Send(context.Background(), navire.Event{
        Key:       "fake_cicd",
        Variant:   "deployment_failed",
        Timestamp: time.Now().UTC(),
        Data: map[string]any{
            "service": "example-api",
            "version": "1.4.2",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
}
```

`Key`, `Variant`, `Timestamp`, and `Data` are required. The key and variant must reference an existing Navire template definition.

## Configuration

```go
type Config struct {
    BaseURL string
    Timeout time.Duration
    Retry   RetryConfig
}
```

| Field | Default | Description |
| --- | --- | --- |
| `BaseURL` | Required | Base URL of the Navire instance. |
| `Timeout` | `10s` | Timeout applied to each HTTP attempt. A negative value is invalid. |
| `Retry` | Disabled | Optional retry policy for transient failures. |

The publisher appends `/api/v1/events` to `BaseURL`. A base path is preserved, while URL credentials, query parameters, and fragments are rejected.

### Retry Configuration

```go
publisher, err := navire.New(navire.Config{
    BaseURL: "https://navire.example.com",
    Timeout: 30 * time.Second,
    Retry: navire.RetryConfig{
        Enabled:     true,
        MaxAttempts: 3,
        InitialWait: 5 * time.Second,
        MaxWait:     30 * time.Second,
        Backoff:     navire.BackoffExponential,
    },
})
```

| Field | Default when enabled | Description |
| --- | --- | --- |
| `MaxAttempts` | `3` | Maximum attempts, including the initial request. |
| `InitialWait` | `5s` | Delay after the first failed attempt. |
| `MaxWait` | `30s` | Maximum delay between attempts. |
| `Backoff` | `BackoffExponential` | Retry delay strategy. |

Retries apply to transport failures and HTTP `408`, `425`, `429`, and `5xx` responses. A valid positive `Retry-After` delay overrides the calculated delay and is capped by `MaxWait`.

Retries are disabled unless `Enabled` is true. Disabled retry fields are ignored.

## Events

```go
type Event struct {
    Key            string
    Variant        string
    Priority       Priority
    IdempotencyKey string
    Timestamp      time.Time
    Data           map[string]any
}
```

### Required Fields

- `Key` identifies a Navire template. It contains 1 to 50 lowercase letters, digits, hyphens, or underscores and starts with a letter or digit.
- `Variant` explicitly selects a template variant. It contains 1 to 80 letters, digits, periods, hyphens, or underscores and starts with a letter or digit.
- `Timestamp` records when the producer observed the event. Use `time.Now().UTC()` for an immediate event. The publisher never changes it.
- `Data` contains the values used by the selected template. An empty non-nil map is valid.

Navire currently assigns its own processing timestamp after ingestion. The producer timestamp remains explicit in this client contract so applications preserve the event occurrence time and remain compatible with future server behavior.

### Optional Fields

`Priority` overrides the template priority when provided:

```go
Priority: navire.PriorityCritical,
```

Supported values are:

- `PriorityLow`
- `PriorityNormal`
- `PriorityHigh`
- `PriorityCritical`

`IdempotencyKey` supplies an application-defined identifier:

```go
IdempotencyKey: "deployment-123",
```

It may contain up to 128 characters. The publisher does not generate keys or perform local deduplication. The current Navire implementation does not deduplicate repeated publications, so this field must not be interpreted as an exactly-once guarantee.

### Data Constraints

Event data follows the current Navire ingestion limits:

- At most 64 keys.
- Keys contain 1 to 64 letters, digits, periods, hyphens, or underscores and start with a letter or digit.
- Values are strings, finite numbers, booleans, or `nil`.
- Nested objects and arrays are rejected.
- String values contain at most 4096 Unicode characters.

The publisher validates these transport constraints. Navire remains responsible for checking template-specific required fields.

## Publication Semantics

`Send` posts one JSON event to:

```http
POST /api/v1/events
Content-Type: application/json
Accept: application/json
```

A `2xx` response is considered successful. Navire currently returns `202 Accepted` after all execution plans have been published to its Redis or Valkey transport. Acceptance does not mean that notification providers have delivered the resulting messages.

The publisher serializes the event once and reuses the exact payload for every retry. A lost response can therefore cause Navire to process the same event more than once. Enable retries only when duplicate publication is acceptable.

## Context and Timeouts

```go
ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
defer cancel()

if err := publisher.Send(ctx, event); err != nil {
    return fmt.Errorf("publish event: %w", err)
}
```

The configured HTTP timeout applies independently to every attempt. The context controls the complete operation, including all requests and retry delays.

## Error Handling

The package never logs or terminates the application. Errors preserve their causes for `errors.Is` and `errors.As`.

Invalid configuration can be identified with:

```go
if errors.Is(err, navire.ErrInvalidConfig) {
    // Handle invalid publisher configuration.
}
```

Invalid events return `*navire.ValidationError` and match `ErrInvalidEvent`:

```go
var validationErr *navire.ValidationError
if errors.As(err, &validationErr) {
    log.Printf("invalid %s: %s", validationErr.Field, validationErr.Message)
}
```

Failed publications return `*navire.PublishError`, which reports the number of attempts and unwraps the final cause. A non-success Navire response is available as `*navire.ResponseError`:

```go
var responseErr *navire.ResponseError
if errors.As(err, &responseErr) {
    log.Printf("Navire rejected the event: status=%d code=%s", responseErr.StatusCode, responseErr.Code)
}
```

Structured Navire field errors are exposed through `ResponseError.Fields`. Unstructured responses, including deployment-level `403` responses and plain-text rate-limit responses, retain their HTTP status without exposing arbitrary response bodies.

## Concurrency

A `Publisher` is immutable after construction and safe for concurrent use. Each call to `Send` owns its payload, attempt state, and retry timers.

Applications must not mutate an event's `Data` map while `Send` is reading or serializing it.

## Security

- Use HTTPS outside trusted local networks.
- Do not place credentials or sensitive provider data in event fields.
- Base URLs containing user information are rejected.
- Arbitrary server response bodies are not included in returned errors.
- Authentication headers are not sent by the current API.

## Scope

This module publishes events. It does not manage templates, providers, routing, delivery tracking, persistent queues, or local deduplication.

## Versioning

The Go module follows Semantic Versioning. Release tags use the repository subdirectory convention:

```text
go/v<major>.<minor>.<patch>
```

## License

See [LICENCE](./LICENCE).
