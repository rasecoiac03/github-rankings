package app

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/rasecoiac03/github-rankings/internal/gh"
)

func reviewOn(author, state, day string) gh.Review {
	t, err := time.Parse(dateLayout, day)
	if err != nil {
		panic(err)
	}
	return gh.Review{Author: author, State: state, SubmittedAt: t.Add(15 * time.Hour)}
}

func TestReviewersRanksAndSkipsAuthor(t *testing.T) {
	fake := &fakeClient{
		ranged: []gh.Issue{
			{Number: 1, Author: "amy", Repo: "widgets"},
			{Number: 2, Author: "bob", Repo: "widgets"},
		},
		reviews: map[string][]gh.Review{
			"acme/widgets#1": {reviewOn("cara", "APPROVED", "2024-01-01"), reviewOn("amy", "COMMENTED", "2024-01-01"), reviewOn("snyk", "APPROVED", "2024-01-01")},
			"acme/widgets#2": {reviewOn("dee", "CHANGES_REQUESTED", "2024-01-02"), reviewOn("bob", "APPROVED", "2024-01-02")},
		},
	}

	entries, err := Reviewers(context.Background(), fake, ReviewersOptions{
		Org:           "acme",
		DateRange:     "2024-01-01..2024-01-02",
		Exclude:       []string{"snyk"},
		ExcludeAuthor: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Name != "cara" || entries[0].Count != 1 || entries[1].Name != "dee" || entries[1].Count != 1 {
		t.Fatalf("entries = %+v", entries)
	}
	if len(fake.calls) != 1 || !strings.HasPrefix(fake.calls[0], "updated:") {
		t.Fatalf("calls = %v", fake.calls)
	}
}

func TestReviewersIgnoresOutsideWindowAndDuplicates(t *testing.T) {
	fake := &fakeClient{
		ranged: []gh.Issue{{Number: 1, Author: "amy", Repo: "widgets"}},
		reviews: map[string][]gh.Review{
			"acme/widgets#1": {
				reviewOn("cara", "APPROVED", "2024-01-01"),
				reviewOn("cara", "COMMENTED", "2024-01-02"),
				reviewOn("dee", "APPROVED", "2023-12-01"),
				reviewOn("bob", "DISMISSED", "2024-01-01"),
				reviewOn("erin", "PENDING", "2024-01-01"),
				{Author: "fay", State: "APPROVED"},
			},
		},
	}

	entries, err := Reviewers(context.Background(), fake, ReviewersOptions{
		Org:       "acme",
		DateRange: "2024-01-01..2024-01-02",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name != "cara" || entries[0].Count != 1 {
		t.Fatalf("entries = %+v", entries)
	}
}

func TestReviewersReturnsReviewError(t *testing.T) {
	fake := &fakeClient{
		ranged:    []gh.Issue{{Number: 1, Author: "amy", Repo: "widgets"}},
		reviewErr: errors.New("boom"),
	}
	_, err := Reviewers(context.Background(), fake, ReviewersOptions{
		Org:       "acme",
		DateRange: "2024-01-01..2024-01-31",
	})
	if !errors.Is(err, fake.reviewErr) {
		t.Fatalf("err = %v", err)
	}
}

func TestReviewersPrintsProgress(t *testing.T) {
	var buf bytes.Buffer
	previous := reviewProgress
	reviewProgress = &buf
	t.Cleanup(func() { reviewProgress = previous })

	fake := &fakeClient{
		ranged: []gh.Issue{
			{Number: 1, Author: "amy", Repo: "widgets"},
			{Number: 2, Author: "bob", Repo: "widgets"},
		},
		reviews: map[string][]gh.Review{
			"acme/widgets#1": {reviewOn("cara", "APPROVED", "2024-01-01")},
			"acme/widgets#2": {reviewOn("dee", "APPROVED", "2024-01-01")},
		},
	}
	if _, err := Reviewers(context.Background(), fake, ReviewersOptions{
		Org:       "acme",
		DateRange: "2024-01-01..2024-01-02",
	}); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if !strings.Contains(got, "reviews 1/2\n") || !strings.Contains(got, "reviews 2/2\n") {
		t.Fatalf("progress = %q", got)
	}
}

func TestReviewersSkipsMissingPullRequest(t *testing.T) {
	fake := &fakeClient{
		ranged: []gh.Issue{
			{Number: 1, Author: "amy", Repo: "gone"},
			{Number: 2, Author: "bob", Repo: "widgets"},
		},
		missing: map[string]bool{"acme/gone#1": true},
		reviews: map[string][]gh.Review{
			"acme/widgets#2": {reviewOn("cara", "APPROVED", "2024-01-15")},
		},
	}
	entries, err := Reviewers(context.Background(), fake, ReviewersOptions{
		Org:       "acme",
		DateRange: "2024-01-01..2024-01-31",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name != "cara" || entries[0].Count != 1 {
		t.Fatalf("entries = %+v", entries)
	}
}

func TestReviewersRequiresDateRange(t *testing.T) {
	_, err := Reviewers(context.Background(), &fakeClient{}, ReviewersOptions{
		Org:       "acme",
		DateRange: "nope",
	})
	if err == nil {
		t.Fatal("expected error")
	}
}
