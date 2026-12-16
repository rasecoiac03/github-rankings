package gh

import (
	"context"
	"time"
)

// Issue is a pull request returned by issue search.
type Issue struct {
	Number int
	Author string
	Repo   string
}

// Review is one review on a pull request.
type Review struct {
	Author string
}

// Client is the GitHub operations the rankings use.
type Client interface {
	SearchIssues(ctx context.Context, query string) ([]Issue, error)
	SearchCreatedRange(ctx context.Context, baseQuery string, from, to time.Time) ([]Issue, error)
	ListReviews(ctx context.Context, owner, repo string, number int) ([]Review, error)
}
