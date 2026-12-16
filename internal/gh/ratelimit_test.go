package gh

import (
	"testing"
	"time"

	"github.com/google/go-github/v93/github"
)

func TestRateLimitWait(t *testing.T) {
	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	reset := now.Add(2 * time.Minute)
	wait, ok := rateLimitWait(&github.RateLimitError{
		Rate: github.Rate{Reset: github.Timestamp{Time: reset}},
	}, now)
	if !ok {
		t.Fatal("expected primary rate limit to be retryable")
	}
	if wait != 2*time.Minute {
		t.Fatalf("wait = %s", wait)
	}

	past := now.Add(-time.Minute)
	wait, ok = rateLimitWait(&github.RateLimitError{
		Rate: github.Rate{Reset: github.Timestamp{Time: past}},
	}, now)
	if !ok || wait != 0 {
		t.Fatalf("past reset: wait=%s ok=%v", wait, ok)
	}

	retryAfter := 15 * time.Second
	wait, ok = rateLimitWait(&github.AbuseRateLimitError{RetryAfter: &retryAfter}, now)
	if !ok || wait != retryAfter {
		t.Fatalf("abuse Retry-After: wait=%s ok=%v", wait, ok)
	}

	wait, ok = rateLimitWait(&github.AbuseRateLimitError{}, now)
	if !ok || wait != 30*time.Second {
		t.Fatalf("abuse default: wait=%s ok=%v", wait, ok)
	}

	if _, ok = rateLimitWait(errString("nope"), now); ok {
		t.Fatal("unrelated error should not be retryable")
	}
}

type errString string

func (e errString) Error() string { return string(e) }
