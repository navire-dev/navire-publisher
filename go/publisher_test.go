package navire

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type publisherRoundTripFunc func(*http.Request) (*http.Response, error)

func (fn publisherRoundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func TestSendPublishesEvent(t *testing.T) {
	event := validEvent()
	client := &http.Client{Transport: publisherRoundTripFunc(func(request *http.Request) (*http.Response, error) {
		const endpointPath = "/api/v1/events"
		if request.URL.Path != endpointPath {
			t.Errorf("path = %q, want %q", request.URL.Path, endpointPath)
		}
		if request.Header.Get("Authorization") != "" {
			t.Errorf("Authorization = %q, want empty", request.Header.Get("Authorization"))
		}
		var got Event
		if err := json.NewDecoder(request.Body).Decode(&got); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if got.Key != event.Key || got.Variant != event.Variant || !got.Timestamp.Equal(event.Timestamp) {
			t.Errorf("event = %#v, want %#v", got, event)
		}
		return publisherResponse(http.StatusAccepted, `{"status":"accepted"}`), nil
	})}
	publisher := mustTestPublisher(t, Config{BaseURL: "https://navire.example.com"}, client)

	if err := publisher.Send(t.Context(), event); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
}

func TestSendReturnsStructuredResponseError(t *testing.T) {
	client := &http.Client{Transport: publisherRoundTripFunc(func(*http.Request) (*http.Response, error) {
		body := `{"error":{"code":"validation_failed","message":"request validation failed",` +
			`"fields":[{"field":"variant","code":"required","message":"is required"}]}}`
		return publisherResponse(http.StatusUnprocessableEntity, body), nil
	})}
	publisher := mustTestPublisher(t, Config{BaseURL: "https://navire.example.com"}, client)

	err := publisher.Send(t.Context(), validEvent())
	var publishErr *PublishError
	if !errors.As(err, &publishErr) || publishErr.Attempts != 1 {
		t.Fatalf("Send() error = %#v, want one-attempt PublishError", err)
	}
	var responseErr *ResponseError
	if !errors.As(err, &responseErr) {
		t.Fatalf("Send() error = %T, want ResponseError", err)
	}
	if responseErr.StatusCode != http.StatusUnprocessableEntity || responseErr.Code != "validation_failed" || len(responseErr.Fields) != 1 {
		t.Fatalf("response error = %#v", responseErr)
	}
}

func TestSendRetriesTransientFailureWithIdenticalPayload(t *testing.T) {
	var mu sync.Mutex
	var payloads [][]byte
	client := &http.Client{Transport: publisherRoundTripFunc(func(request *http.Request) (*http.Response, error) {
		payload, err := io.ReadAll(request.Body)
		if err != nil {
			t.Fatalf("read payload: %v", err)
		}
		mu.Lock()
		payloads = append(payloads, payload)
		attempt := len(payloads)
		mu.Unlock()
		if attempt == 1 {
			return publisherResponse(http.StatusServiceUnavailable, ""), nil
		}
		return publisherResponse(http.StatusAccepted, ""), nil
	})}
	publisher := mustTestPublisher(t, Config{
		BaseURL: "https://navire.example.com",
		Retry:   RetryConfig{Enabled: true, MaxAttempts: 2, InitialWait: time.Millisecond, MaxWait: time.Millisecond},
	}, client)

	if err := publisher.Send(t.Context(), validEvent()); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if len(payloads) != 2 || !bytes.Equal(payloads[0], payloads[1]) {
		t.Fatalf("payloads differ across attempts: %q and %q", payloads[0], payloads[1])
	}
}

func TestSendDoesNotRetryNonTransientFailure(t *testing.T) {
	var attempts atomic.Int32
	client := &http.Client{Transport: publisherRoundTripFunc(func(*http.Request) (*http.Response, error) {
		attempts.Add(1)
		return publisherResponse(http.StatusBadRequest, ""), nil
	})}
	publisher := mustTestPublisher(t, Config{
		BaseURL: "https://navire.example.com",
		Retry:   RetryConfig{Enabled: true, MaxAttempts: 3, InitialWait: time.Millisecond, MaxWait: time.Millisecond},
	}, client)

	if err := publisher.Send(t.Context(), validEvent()); err == nil {
		t.Fatal("Send() error = nil, want failure")
	}
	if got := attempts.Load(); got != 1 {
		t.Fatalf("attempts = %d, want 1", got)
	}
}

func TestSendStopsRetryDelayOnCancellation(t *testing.T) {
	client := &http.Client{Transport: publisherRoundTripFunc(func(*http.Request) (*http.Response, error) {
		return publisherResponse(http.StatusServiceUnavailable, ""), nil
	})}
	publisher := mustTestPublisher(t, Config{
		BaseURL: "https://navire.example.com",
		Retry:   RetryConfig{Enabled: true, MaxAttempts: 3, InitialWait: time.Hour, MaxWait: time.Hour},
	}, client)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := publisher.Send(ctx, validEvent())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Send() error = %v, want context.Canceled", err)
	}
}

func TestPublisherIsSafeForConcurrentUse(t *testing.T) {
	client := &http.Client{Transport: publisherRoundTripFunc(func(*http.Request) (*http.Response, error) {
		return publisherResponse(http.StatusAccepted, ""), nil
	})}
	publisher := mustTestPublisher(t, Config{BaseURL: "https://navire.example.com"}, client)

	const publications = 20
	errorsChannel := make(chan error, publications)
	var group sync.WaitGroup
	for range publications {
		group.Add(1)
		go func() {
			defer group.Done()
			errorsChannel <- publisher.Send(context.Background(), validEvent())
		}()
	}
	group.Wait()
	close(errorsChannel)
	for err := range errorsChannel {
		if err != nil {
			t.Fatalf("concurrent Send() error = %v", err)
		}
	}
}

func mustTestPublisher(t *testing.T, config Config, client *http.Client) *Publisher {
	t.Helper()
	publisher, err := newPublisher(config, client)
	if err != nil {
		t.Fatalf("newPublisher() error = %v", err)
	}
	return publisher
}

func publisherResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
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
