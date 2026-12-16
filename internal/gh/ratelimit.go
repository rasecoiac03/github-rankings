package gh

import (
	"time"

	"github.com/google/go-github/v93/github"
)

// rateLimitWait reports how long to sleep before retrying a GitHub rate-limit error.
// Primary limits wait until the reset instant. Abuse limits honor Retry-After.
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
