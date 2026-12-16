package cmd

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/go-github/v48/github"
)

const dateLayout = "2006-01-02"

func parseDateRange(dateRange string) (time.Time, time.Time, error) {
	parts := strings.Split(dateRange, "..")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return time.Time{}, time.Time{}, fmt.Errorf("date-range must be yyyy-MM-dd..yyyy-MM-dd")
	}

	from, err := time.Parse(dateLayout, parts[0])
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("parse date-range start: %w", err)
	}
	to, err := time.Parse(dateLayout, parts[1])
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("parse date-range end: %w", err)
	}
	if from.After(to) {
		return time.Time{}, time.Time{}, fmt.Errorf("date-range start %s is after end %s", parts[0], parts[1])
	}
	return from, to, nil
}

// eachDay returns every calendar day from from through to, inclusive.
// Both instants must be UTC midnights from time.Parse(dateLayout).
func eachDay(from, to time.Time) []string {
	days := make([]string, 0)
	for !from.After(to) {
		days = append(days, from.Format(dateLayout))
		from = from.Add(24 * time.Hour)
	}
	return days
}

func buildPullRequestQuery(org, user, dateQuery string) string {
	query := fmt.Sprintf("NOT Snyk is:pr archived:false org:%s", org)
	if dateQuery != "" {
		query += " created:" + dateQuery
	}
	if user != "" {
		query += " author:" + user
	}
	return query
}

func repoNameFromURL(org, repositoryURL string) string {
	prefix := "https://api.github.com/repos/" + org + "/"
	return strings.TrimPrefix(repositoryURL, prefix)
}

func sortedLogins(counts map[string]int) []string {
	users := make([]string, 0, len(counts))
	for login := range counts {
		users = append(users, login)
	}
	sort.SliceStable(users, func(i, j int) bool {
		if counts[users[i]] != counts[users[j]] {
			return counts[users[i]] > counts[users[j]]
		}
		return users[i] < users[j]
	})
	return users
}

func renderMarkdownRanking(users []string, counts map[string]int) string {
	var b strings.Builder
	b.WriteString("| user | count |\n| ---- | ----- |")
	for _, user := range users {
		fmt.Fprintf(&b, "\n| %s | %d |", user, counts[user])
	}
	return b.String()
}

// rateLimitWait reports how long to sleep before retrying a GitHub rate-limit error.
// Primary limits wait until the reset instant. Abuse limits honor Retry-After.
func rateLimitWait(err error, now time.Time) (time.Duration, bool) {
	if rateLimitErr, ok := err.(*github.RateLimitError); ok {
		wait := rateLimitErr.Rate.Reset.Time.Sub(now)
		if wait < 0 {
			wait = 0
		}
		return wait, true
	}

	if abuseErr, ok := err.(*github.AbuseRateLimitError); ok {
		if abuseErr.RetryAfter != nil {
			return *abuseErr.RetryAfter, true
		}
		return 30 * time.Second, true
	}

	return 0, false
}
