package gh

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/go-github/v93/github"
)

func TestCallRetriesUntilSuccess(t *testing.T) {
	attempts := 0
	got, err := call(context.Background(), func() (string, error) {
		attempts++
		if attempts < 3 {
			return "", rateLimitErr(time.Now().Add(-time.Second))
		}
		return "ok", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != "ok" || attempts != 3 {
		t.Fatalf("got %q after %d attempts", got, attempts)
	}
}

func TestCallDoesNotWaitAfterFinalAttempt(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	attempts := 0
	_, err := call(ctx, func() (string, error) {
		attempts++
		if attempts == maxRateLimitAttempts {
			cancel()
			return "", rateLimitErr(time.Now().Add(time.Hour))
		}
		return "", rateLimitErr(time.Now().Add(-time.Second))
	})
	if attempts != maxRateLimitAttempts {
		t.Fatalf("attempts = %d", attempts)
	}
	if errors.Is(err, context.Canceled) {
		t.Fatal("slept after the final rate-limit attempt")
	}
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCallStopsAfterMaxAttempts(t *testing.T) {
	attempts := 0
	_, err := call(context.Background(), func() (string, error) {
		attempts++
		return "", rateLimitErr(time.Now().Add(-time.Second))
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if attempts != maxRateLimitAttempts {
		t.Fatalf("attempts = %d", attempts)
	}
}

func TestSleepReturnsWhenContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := sleep(ctx, time.Hour)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
}

func rateLimitErr(reset time.Time) error {
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/search/issues", nil)
	if err != nil {
		panic(err)
	}
	return &github.RateLimitError{
		Rate:     github.Rate{Reset: github.Timestamp{Time: reset}},
		Response: &http.Response{StatusCode: http.StatusForbidden, Request: req},
		Message:  "rate limit",
	}
}
