package gh

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// maxRateLimitAttempts bounds how many times one request is retried after
// GitHub asks us to wait. Without a cap a long reset would retry forever.
const maxRateLimitAttempts = 5

func call[T any](ctx context.Context, fn func() (T, error)) (T, error) {
	var zero T
	var err error
	for attempt := 1; attempt <= maxRateLimitAttempts; attempt++ {
		var value T
		value, err = fn()
		wait, retry := rateLimitWait(err, time.Now())
		if !retry {
			return value, err
		}
		if attempt == maxRateLimitAttempts {
			break
		}
		slog.Debug("rate limit", "wait", wait.String(), "attempt", attempt)
		if sleepErr := sleep(ctx, wait); sleepErr != nil {
			return zero, sleepErr
		}
	}
	return zero, fmt.Errorf("github rate limit: %w", err)
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
