package app

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/rasecoiac03/github-rankings/internal/gh"
)

type fakeClient struct {
	issues    map[string][]gh.Issue
	ranged    []gh.Issue
	reviews   map[string][]gh.Review
	reviewErr error
	repos     []gh.Repo
	commits   []gh.Commit
	calls     []string
}

func (f *fakeClient) SearchIssues(_ context.Context, query string) ([]gh.Issue, error) {
	f.calls = append(f.calls, query)
	return f.issues[query], nil
}

func (f *fakeClient) SearchCreatedRange(_ context.Context, baseQuery string, _, _ time.Time) ([]gh.Issue, error) {
	f.calls = append(f.calls, "range:"+baseQuery)
	return f.ranged, nil
}

func (f *fakeClient) SearchUpdatedRange(_ context.Context, baseQuery string, _, _ time.Time) ([]gh.Issue, error) {
	f.calls = append(f.calls, "updated:"+baseQuery)
	return f.ranged, nil
}

func (f *fakeClient) SearchCommitsRange(_ context.Context, _ string, _, _ time.Time) ([]gh.Commit, error) {
	return f.commits, nil
}

func (f *fakeClient) ListOrgRepos(_ context.Context, _ string) ([]gh.Repo, error) {
	return f.repos, nil
}

func (f *fakeClient) ListReviews(_ context.Context, owner, repo string, number int) ([]gh.Review, error) {
	if f.reviewErr != nil {
		return nil, f.reviewErr
	}
	key := owner + "/" + repo + "#" + strconv.Itoa(number)
	return f.reviews[key], nil
}

func TestPullsRanksAuthorsAcrossDays(t *testing.T) {
	fake := &fakeClient{ranged: []gh.Issue{
		{Number: 1, Author: "amy", Repo: "widgets"},
		{Number: 2, Author: "bob", Repo: "widgets"},
		{Number: 3, Author: "amy", Repo: "widgets"},
		{Author: ""},
	}}

	entries, err := Pulls(context.Background(), fake, PullsOptions{
		Org:       "acme",
		DateRange: "2024-01-01..2024-01-02",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Name != "amy" || entries[0].Count != 2 || entries[1].Name != "bob" || entries[1].Count != 1 {
		t.Fatalf("entries = %+v", entries)
	}
}

func TestPullsRequiresValidDateRange(t *testing.T) {
	_, err := Pulls(context.Background(), &fakeClient{}, PullsOptions{
		Org:       "acme",
		DateRange: "2024-02-01..2024-01-01",
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestPullsLogsReviewsWhenRequested(t *testing.T) {
	fake := &fakeClient{
		issues: map[string][]gh.Issue{
			pullRequestQuery("acme", "amy", nil): {
				{Number: 7, Author: "amy", Repo: "widgets"},
			},
		},
		reviews: map[string][]gh.Review{
			"acme/widgets#7": {{Author: "bob"}},
		},
	}

	entries, err := Pulls(context.Background(), fake, PullsOptions{
		Org:            "acme",
		User:           "amy",
		IncludeReviews: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name != "amy" || entries[0].Count != 1 {
		t.Fatalf("entries = %+v", entries)
	}
	if len(fake.calls) != 1 {
		t.Fatalf("calls = %v", fake.calls)
	}
}
