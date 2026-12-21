package app

import (
	"context"
	"testing"
	"time"

	"github.com/rasecoiac03/github-rankings/internal/gh"
)

func openedAt(number int, author, repo, day string) gh.Issue {
	t, err := time.Parse(dateLayout, day)
	if err != nil {
		panic(err)
	}
	return gh.Issue{Number: number, Author: author, Repo: repo, CreatedAt: t}
}

func reviewAt(author, state, stamp string) gh.Review {
	t, err := time.Parse(time.RFC3339, stamp)
	if err != nil {
		panic(err)
	}
	return gh.Review{Author: author, State: state, SubmittedAt: t}
}

func TestLoadMedianWaitingAndAuthor(t *testing.T) {
	fake := &fakeClient{
		ranged: []gh.Issue{
			openedAt(1, "amy", "widgets", "2024-01-01"),
			openedAt(2, "bob", "widgets", "2024-01-01"),
			openedAt(3, "cara", "widgets", "2024-01-02"),
			openedAt(4, "dee", "widgets", "2024-01-02"),
		},
		reviews: map[string][]gh.Review{
			"acme/widgets#1": {
				reviewAt("amy", "APPROVED", "2024-01-01T01:00:00Z"),
				reviewAt("erin", "APPROVED", "2024-01-01T02:00:00Z"),
			},
			"acme/widgets#2": {reviewAt("erin", "COMMENTED", "2024-01-01T04:00:00Z")},
			"acme/widgets#3": {reviewAt("fay", "CHANGES_REQUESTED", "2024-01-02T10:00:00Z")},
			"acme/widgets#4": {reviewAt("erin", "DISMISSED", "2024-01-02T01:00:00Z")},
		},
	}

	report, err := Load(context.Background(), fake, LoadOptions{
		Org:       "acme",
		DateRange: "2024-01-01..2024-01-02",
		Exclude:   []string{"snyk"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.Opened != 4 || report.Reviewed != 3 || report.Waiting != 1 {
		t.Fatalf("counts = %+v", report)
	}
	// waits: 2h, 4h, 10h. median 4, p90 index ceil(2.7)-1 = 2 -> 10
	if report.MedianHours != 4 || report.P90Hours != 10 {
		t.Fatalf("wait = median %v p90 %v", report.MedianHours, report.P90Hours)
	}
	if len(report.FirstReviewers) != 2 || report.FirstReviewers[0].Name != "erin" || report.FirstReviewers[0].Count != 2 {
		t.Fatalf("reviewers = %+v", report.FirstReviewers)
	}
	if report.TopTwoShare != 1 {
		t.Fatalf("share = %v", report.TopTwoShare)
	}
}

func TestLoadEvenMedianAndLateReview(t *testing.T) {
	fake := &fakeClient{
		ranged: []gh.Issue{
			openedAt(1, "amy", "widgets", "2024-01-31"),
			openedAt(2, "bob", "widgets", "2024-01-31"),
		},
		reviews: map[string][]gh.Review{
			"acme/widgets#1": {reviewAt("cara", "APPROVED", "2024-01-31T02:00:00Z")},
			"acme/widgets#2": {reviewAt("dee", "APPROVED", "2024-02-02T00:00:00Z")},
		},
	}
	report, err := Load(context.Background(), fake, LoadOptions{
		Org:       "acme",
		DateRange: "2024-01-01..2024-01-31",
	})
	if err != nil {
		t.Fatal(err)
	}
	// 2h and 48h, even count, median is the average: 25
	if report.Reviewed != 2 || report.MedianHours != 25 {
		t.Fatalf("report = %+v", report)
	}
}

func TestPreviousRangeKeepsTheSameLength(t *testing.T) {
	cases := []struct {
		from, to, prevFrom, prevTo string
	}{
		{"2024-01-01", "2024-01-31", "2023-12-01", "2023-12-31"},
		{"2024-03-01", "2024-03-31", "2024-01-30", "2024-02-29"},
	}
	for _, tc := range cases {
		from, err := time.Parse(dateLayout, tc.from)
		if err != nil {
			t.Fatal(err)
		}
		to, err := time.Parse(dateLayout, tc.to)
		if err != nil {
			t.Fatal(err)
		}
		prevFrom, prevTo := previousRange(from, to)
		if prevFrom.Format(dateLayout) != tc.prevFrom || prevTo.Format(dateLayout) != tc.prevTo {
			t.Fatalf("%s..%s previous = %s..%s", tc.from, tc.to, prevFrom.Format(dateLayout), prevTo.Format(dateLayout))
		}
	}
}

func TestLoadSkipsMissingPullRequest(t *testing.T) {
	fake := &fakeClient{
		ranged: []gh.Issue{
			openedAt(1, "amy", "gone", "2024-01-01"),
			openedAt(2, "bob", "widgets", "2024-01-01"),
		},
		missing: map[string]bool{"acme/gone#1": true},
		reviews: map[string][]gh.Review{
			"acme/widgets#2": {reviewAt("cara", "APPROVED", "2024-01-01T03:00:00Z")},
		},
	}
	report, err := Load(context.Background(), fake, LoadOptions{
		Org:       "acme",
		DateRange: "2024-01-01..2024-01-31",
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.Opened != 1 || report.Reviewed != 1 || report.MedianHours != 3 {
		t.Fatalf("report = %+v", report)
	}
}
