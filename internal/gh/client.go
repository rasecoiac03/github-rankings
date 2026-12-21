package gh

import (
	"context"
	"time"
)

// Issue is a pull request returned by issue search.
type Issue struct {
	Number    int
	Author    string
	Repo      string
	CreatedAt time.Time
}

// Review is one review on a pull request.
type Review struct {
	Author      string
	State       string
	SubmittedAt time.Time
}

// Repo is a repository in an organization.
type Repo struct {
	Name     string
	Language string
	Archived bool
	Fork     bool
}

// Commit is one commit returned by commit search.
type Commit struct {
	SHA  string
	Repo string
}

// Client is the GitHub operations the rankings use.
type Client interface {
	SearchIssues(ctx context.Context, query string) ([]Issue, error)
	SearchCreatedRange(ctx context.Context, baseQuery string, from, to time.Time) ([]Issue, error)
	SearchUpdatedRange(ctx context.Context, baseQuery string, from, to time.Time) ([]Issue, error)
	SearchCommitsRange(ctx context.Context, baseQuery string, from, to time.Time) ([]Commit, error)
	ListReviews(ctx context.Context, owner, repo string, number int) ([]Review, error)
	ListOrgRepos(ctx context.Context, org string) ([]Repo, error)
}
