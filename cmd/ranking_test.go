package cmd

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-github/v48/github"
)

func TestParseDateRange(t *testing.T) {
	from, to, err := parseDateRange("2024-01-01..2024-01-03")
	if err != nil {
		t.Fatalf("parseDateRange: %v", err)
	}
	if got := from.Format(dateLayout); got != "2024-01-01" {
		t.Fatalf("from = %s", got)
	}
	if got := to.Format(dateLayout); got != "2024-01-03" {
		t.Fatalf("to = %s", got)
	}

	cases := []string{
		"2024-01-01",
		"2024-01-01..",
		"..2024-01-01",
		"not-a-date..2024-01-01",
		"2024-01-03..2024-01-01",
	}
	for _, dateRange := range cases {
		t.Run(dateRange, func(t *testing.T) {
			_, _, err := parseDateRange(dateRange)
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestEachDayInclusive(t *testing.T) {
	from, to, err := parseDateRange("2024-01-01..2024-01-03")
	if err != nil {
		t.Fatal(err)
	}
	got := eachDay(from, to)
	want := []string{"2024-01-01", "2024-01-02", "2024-01-03"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("eachDay = %v, want %v", got, want)
	}

	same, _, err := parseDateRange("2024-05-01..2024-05-01")
	if err != nil {
		t.Fatal(err)
	}
	got = eachDay(same, same)
	if len(got) != 1 || got[0] != "2024-05-01" {
		t.Fatalf("single day = %v", got)
	}
}

func TestBuildPullRequestQuery(t *testing.T) {
	got := buildPullRequestQuery("acme", "octocat", "2024-01-02")
	want := "NOT Snyk is:pr archived:false org:acme created:2024-01-02 author:octocat"
	if got != want {
		t.Fatalf("query = %q, want %q", got, want)
	}

	got = buildPullRequestQuery("acme", "", "")
	want = "NOT Snyk is:pr archived:false org:acme"
	if got != want {
		t.Fatalf("query = %q, want %q", got, want)
	}
}

func TestRepoNameFromURL(t *testing.T) {
	got := repoNameFromURL("acme", "https://api.github.com/repos/acme/widgets")
	if got != "widgets" {
		t.Fatalf("repo = %q", got)
	}
}

func TestSortedLoginsStableTieBreak(t *testing.T) {
	counts := map[string]int{
		"zoe":  2,
		"amy":  5,
		"bob":  2,
		"cara": 5,
	}
	got := sortedLogins(counts)
	want := []string{"amy", "cara", "bob", "zoe"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("sorted = %v, want %v", got, want)
	}
}

func TestRenderMarkdownRanking(t *testing.T) {
	counts := map[string]int{"amy": 3, "bob": 1}
	got := renderMarkdownRanking([]string{"amy", "bob"}, counts)
	want := "| user | count |\n| ---- | ----- |\n| amy | 3 |\n| bob | 1 |"
	if got != want {
		t.Fatalf("markdown = %q, want %q", got, want)
	}
}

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

	if _, ok = rateLimitWait(assertErr("nope"), now); ok {
		t.Fatal("unrelated error should not be retryable")
	}
}

type assertErr string

func (e assertErr) Error() string { return string(e) }
