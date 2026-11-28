package domain

import (
	"fmt"
	"time"
)

// StoryboardError indicates that storyboard.json violates schema or semantic contracts.
type StoryboardError struct {
	Message string
}

func (e *StoryboardError) Error() string {
	return e.Message
}

// TimingError indicates that narration lengths violate the planned runtime bounds.
type TimingError struct {
	Message string
}

func (e *TimingError) Error() string {
	return e.Message
}

// ConfigError indicates that environment or prerequisite setup is missing.
type ConfigError struct {
	Message string
}

func (e *ConfigError) Error() string {
	return e.Message
}

// RetryableError indicates a transient provider or network failure worth retrying.
type RetryableError struct {
	Message    string
	RetryAfter time.Duration
}

func (e *RetryableError) Error() string {
	if e.RetryAfter > 0 {
		return fmt.Sprintf("%s (retry after %v)", e.Message, e.RetryAfter)
	}
	return e.Message
}

// ProviderError indicates an unrecoverable failure from an external service.
type ProviderError struct {
	Message string
	Cause   error
}

func (e *ProviderError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *ProviderError) Unwrap() error {
	return e.Cause
}

// QuotaError indicates that an external provider's usage allowance is exhausted.
type QuotaError struct {
	Message    string
	RetryAfter time.Duration
}

func (e *QuotaError) Error() string {
	if e.RetryAfter > 0 {
		return fmt.Sprintf("%s (retry after %v)", e.Message, e.RetryAfter)
	}
	return e.Message
}

// SplitError indicates that an audio take could not be cleanly partitioned at pauses.
type SplitError struct {
	Message string
}

func (e *SplitError) Error() string {
	return e.Message
}
