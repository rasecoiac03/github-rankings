package app

import (
	"context"
	"errors"
	"testing"

	"github.com/rasecoiac03/github-rankings/internal/gh"
)

func TestReviewersRanksAndSkipsAuthor(t *testing.T) {
	fake := &fakeClient{
		ranged: []gh.Issue{
			{Number: 1, Author: "amy", Repo: "widgets"},
			{Number: 2, Author: "bob", Repo: "widgets"},
		},
		reviews: map[string][]gh.Review{
			"acme/widgets#1": {{Author: "cara"}, {Author: "amy"}, {Author: "snyk"}},
			"acme/widgets#2": {{Author: "dee"}, {Author: "bob"}},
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

func TestReviewersRequiresDateRange(t *testing.T) {
	_, err := Reviewers(context.Background(), &fakeClient{}, ReviewersOptions{
		Org:       "acme",
		DateRange: "nope",
	})
	if err == nil {
		t.Fatal("expected error")
	}
}
