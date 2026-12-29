package sender

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func TestSendBuildsJSONRequest(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", request.Method)
		}
		if request.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", request.Header.Get("Content-Type"))
		}
		if request.Header.Get("Authorization") != "" {
			t.Errorf("Authorization = %q, want empty", request.Header.Get("Authorization"))
		}
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if string(body) != `{"key":"test"}` {
			t.Errorf("body = %s", body)
		}
		return response(http.StatusAccepted, `{}`), nil
	})}

	if err := New(client, "https://navire.example.com/api/v1/events").Send(t.Context(), []byte(`{"key":"test"}`)); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
}

func TestSendDecodesStructuredError(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		body := `{"error":{"code":"validation_failed","message":"request validation failed",` +
			`"fields":[{"field":"key","code":"required","message":"is required"}]}}`
		response := response(http.StatusUnprocessableEntity, body)
		response.Header.Set("Retry-After", "12")
		return response, nil
	})}

	err := New(client, "https://navire.example.com/api/v1/events").Send(t.Context(), []byte(`{}`))
	var responseErr *Error
	if !errors.As(err, &responseErr) {
		t.Fatalf("Send() error = %T, want *Error", err)
	}
	if responseErr.Code != "validation_failed" || len(responseErr.Fields) != 1 {
		t.Fatalf("response error = %#v", responseErr)
	}
	if responseErr.RetryAfter != 12*time.Second {
		t.Fatalf("RetryAfter = %s, want 12s", responseErr.RetryAfter)
	}
}

func response(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}
