// Package config owns Publisher configuration validation and normalization.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/navire-dev/navire-publisher/go/internal/failure"
)

const (
	defaultTimeout     = 10 * time.Second
	defaultMaxAttempts = 3
	defaultInitialWait = 5 * time.Second
	defaultMaximumWait = 30 * time.Second
	eventsEndpointPath = "/api/v1/events"
)

// BackoffStrategy identifies how the delay between publication attempts grows.
type BackoffStrategy string

const (
	// BackoffExponential doubles the retry delay after each failed attempt.
	BackoffExponential BackoffStrategy = "exponential"
)

// RetryConfig configures retries for transient publication failures.
type RetryConfig struct {
	Enabled     bool
	MaxAttempts int
	InitialWait time.Duration
	MaxWait     time.Duration
	Backoff     BackoffStrategy
}

// Config configures a Publisher connection and its transport behavior.
type Config struct {
	BaseURL string
	Timeout time.Duration
	Retry   RetryConfig
}

// Normalized is validated configuration used by the Publisher.
type Normalized struct {
	Endpoint string
	Timeout  time.Duration
	Retry    RetryConfig
}

// Normalize validates and applies defaults to public configuration.
func Normalize(config Config) (Normalized, error) {
	endpoint, err := eventEndpoint(config.BaseURL)
	if err != nil {
		return Normalized{}, fmt.Errorf("%w: base URL: %w", failure.ErrInvalidConfig, err)
	}

	timeout := config.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	if timeout < 0 {
		return Normalized{}, fmt.Errorf("%w: timeout must not be negative", failure.ErrInvalidConfig)
	}

	retry, err := normalizeRetry(config.Retry)
	if err != nil {
		return Normalized{}, err
	}
	return Normalized{Endpoint: endpoint, Timeout: timeout, Retry: retry}, nil
}

func eventEndpoint(baseURL string) (string, error) {
	if strings.TrimSpace(baseURL) == "" {
		return "", errors.New("is required")
	}
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("parse: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", errors.New("scheme must be http or https")
	}
	if parsed.Host == "" {
		return "", errors.New("host is required")
	}
	if parsed.User != nil {
		return "", errors.New("userinfo is not allowed")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", errors.New("query and fragment are not allowed")
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/") + eventsEndpointPath
	return parsed.String(), nil
}

func normalizeRetry(config RetryConfig) (RetryConfig, error) {
	if !config.Enabled {
		return RetryConfig{MaxAttempts: 1}, nil
	}
	if config.MaxAttempts == 0 {
		config.MaxAttempts = defaultMaxAttempts
	}
	if config.InitialWait == 0 {
		config.InitialWait = defaultInitialWait
	}
	if config.MaxWait == 0 {
		config.MaxWait = defaultMaximumWait
	}
	if config.Backoff == "" {
		config.Backoff = BackoffExponential
	}
	if config.MaxAttempts < 2 {
		return RetryConfig{}, fmt.Errorf("%w: retry max attempts must be at least 2", failure.ErrInvalidConfig)
	}
	if config.InitialWait < 0 {
		return RetryConfig{}, fmt.Errorf("%w: retry initial wait must not be negative", failure.ErrInvalidConfig)
	}
	if config.MaxWait < 0 {
		return RetryConfig{}, fmt.Errorf("%w: retry maximum wait must not be negative", failure.ErrInvalidConfig)
	}
	if config.MaxWait < config.InitialWait {
		return RetryConfig{}, fmt.Errorf("%w: retry maximum wait must be greater than or equal to initial wait", failure.ErrInvalidConfig)
	}
	if config.Backoff != BackoffExponential {
		return RetryConfig{}, fmt.Errorf("%w: unsupported retry backoff %q", failure.ErrInvalidConfig, config.Backoff)
	}
	return config, nil
}
