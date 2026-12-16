package app

import (
	"context"
	"strings"
	"sync"

	"github.com/rasecoiac03/github-rankings/internal/gh"
	"github.com/rasecoiac03/github-rankings/internal/rank"
	"golang.org/x/sync/errgroup"
)

// reviewWorkers caps concurrent review fetches so a large org does not
// trip GitHub's secondary rate limit.
const reviewWorkers = 4

// ReviewersOptions selects which reviews to rank.
type ReviewersOptions struct {
	Org           string
	DateRange     string
	Exclude       []string
	ExcludeAuthor bool
}

// Reviewers ranks people by how many pull request reviews they left.
func Reviewers(ctx context.Context, client gh.Client, opts ReviewersOptions) ([]rank.Entry, error) {
	issues, err := searchPullRequests(ctx, client, PullsOptions{
		Org:       opts.Org,
		DateRange: opts.DateRange,
		Exclude:   opts.Exclude,
	})
	if err != nil {
		return nil, err
	}

	var mu sync.Mutex
	counts := map[string]int{}
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(reviewWorkers)

	for _, issue := range issues {
		if issue.Repo == "" || issue.Number == 0 {
			continue
		}
		issue := issue
		group.Go(func() error {
			reviews, err := client.ListReviews(ctx, opts.Org, issue.Repo, issue.Number)
			if err != nil {
				return err
			}
			mu.Lock()
			defer mu.Unlock()
			for _, review := range reviews {
				if review.Author == "" || excluded(review.Author, opts.Exclude) {
					continue
				}
				if opts.ExcludeAuthor && strings.EqualFold(review.Author, issue.Author) {
					continue
				}
				counts[review.Author]++
			}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	return rank.FromCounts(counts), nil
}
