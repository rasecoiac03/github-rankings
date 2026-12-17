package gh

import (
	"time"

	"github.com/google/go-github/v93/github"
)

// rateLimitWait is how long to sleep, and whether this error is a rate limit.
// Primary limits wait until reset. Abuse limits use Retry-After.
func rateLimitWait(err error, now time.Time) (time.Duration, bool) {
	rateLimitErr, ok := err.(*github.RateLimitError)
	if ok {
		wait := rateLimitErr.Rate.Reset.Sub(now)
		if wait < 0 {
			wait = 0
		}
		return wait, true
	}

	abuseErr, ok := err.(*github.AbuseRateLimitError)
	if ok {
		if abuseErr.RetryAfter != nil {
			return *abuseErr.RetryAfter, true
		}
		return 30 * time.Second, true
	}

	return 0, false
}
