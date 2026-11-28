package pipeline

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"the-lions-share/internal/domain"
	"the-lions-share/internal/storage"
)

// CallWithRetry invokes fn with retry handling, logging each attempt to runs.jsonl.
func CallWithRetry[T any](
	ctx context.Context,
	fn func() (T, error),
	stage, provider, model string,
	params map[string]any,
	shot string,
	seed *int,
	attempts int,
	baseDelay time.Duration,
	logPath string,
	extra map[string]any,
) (T, error) {
	var zero T
	if attempts <= 0 {
		attempts = 3
	}
	if baseDelay <= 0 {
		baseDelay = 2 * time.Second
	}

	baseRecord := map[string]any{
		"stage":    stage,
		"shot":     shot,
		"provider": provider,
		"model":    model,
		"params":   params,
	}
	if seed != nil {
		baseRecord["seed"] = *seed
	} else {
		baseRecord["seed"] = nil
	}
	for k, v := range extra {
		baseRecord[k] = v
	}

	for attempt := 1; attempt <= attempts; attempt++ {
		started := time.Now()
		result, err := fn()
		latency := math.Round(time.Since(started).Seconds()*1000) / 1000

		if err == nil {
			rec := copyMap(baseRecord)
			rec["attempt"] = attempt
			rec["latency_s"] = latency
			rec["status"] = "ok"
			rec["error"] = nil
			_ = storage.LogRun(rec, logPath)
			return result, nil
		}

		// Config errors are never retried and not logged as model attempts
		var cfgErr *domain.ConfigError
		if errors.As(err, &cfgErr) {
			return zero, err
		}

		var retryErr *domain.RetryableError
		isRetryable := errors.As(err, &retryErr)
		last := attempt == attempts

		rec := copyMap(baseRecord)
		rec["attempt"] = attempt
		rec["latency_s"] = latency
		if last || !isRetryable {
			rec["status"] = "failed"
		} else {
			rec["status"] = "retry"
		}
		rec["error"] = err.Error()
		_ = storage.LogRun(rec, logPath)

		if !isRetryable || last {
			return zero, &domain.ProviderError{
				Message: fmt.Sprintf("%s %s failed after %d attempts: %v", provider, model, attempt, err),
				Cause:   err,
			}
		}

		// Determine backoff delay
		delay := baseDelay * time.Duration(1<<(attempt-1))
		if retryErr != nil && retryErr.RetryAfter > 0 {
			delay = retryErr.RetryAfter + 1*time.Second
		}

		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case <-time.After(delay):
		}
	}

	return zero, fmt.Errorf("unreachable")
}

func copyMap(m map[string]any) map[string]any {
	res := make(map[string]any, len(m))
	for k, v := range m {
		res[k] = v
	}
	return res
}
