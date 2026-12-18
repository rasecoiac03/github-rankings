package app

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/rasecoiac03/github-rankings/internal/gh"
	"github.com/rasecoiac03/github-rankings/internal/rank"
	"golang.org/x/sync/errgroup"
)

// Kept small. An unbounded fan-out trips GitHub's secondary rate limit on a big org.
const reviewWorkers = 4

// reviewProgress receives "reviews done/total" lines. Stderr, so the ranking on stdout stays clean.
var reviewProgress io.Writer = os.Stderr

// ReviewersOptions selects which reviews to rank.
type ReviewersOptions struct {
	Org           string
	DateRange     string
	Exclude       []string
	ExcludeAuthor bool
}

// Reviewers ranks people by pull requests they reviewed in the date range.
// A person counts once per pull request, and only for a review submitted on a day in the range.
func Reviewers(ctx context.Context, client gh.Client, opts ReviewersOptions) ([]rank.Entry, error) {
	from, to, err := parseDateRange(opts.DateRange)
	if err != nil {
		return nil, err
	}
	query := pullRequestQuery(opts.Org, "", opts.Exclude)
	slog.Debug("search updated pull requests", "query", query, "from", from.Format(dateLayout), "to", to.Format(dateLayout))
	issues, err := client.SearchUpdatedRange(ctx, query, from, to)
	if err != nil {
		return nil, err
	}

	var jobs []gh.Issue
	for _, issue := range issues {
		if issue.Repo == "" || issue.Number == 0 {
			continue
		}
		jobs = append(jobs, issue)
	}

	var mu sync.Mutex
	counts := map[string]int{}
	seen := map[string]struct{}{}
	done := 0
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(reviewWorkers)

	for _, issue := range jobs {
		issue := issue
		group.Go(func() error {
			reviews, err := client.ListReviews(ctx, opts.Org, issue.Repo, issue.Number)
			if gh.IsNotFound(err) {
				slog.Warn("skipping missing pull request", "pr", fmt.Sprintf("%s/%s#%d", opts.Org, issue.Repo, issue.Number))
				err = nil
			}
			mu.Lock()
			defer mu.Unlock()
			done++
			_, _ = fmt.Fprintf(reviewProgress, "reviews %d/%d\n", done, len(jobs))
			if err != nil {
				return err
			}
			for _, review := range reviews {
				if !reviewCounts(review, from, to) || excluded(review.Author, opts.Exclude) {
					continue
				}
				if opts.ExcludeAuthor && strings.EqualFold(review.Author, issue.Author) {
					continue
				}
				key := fmt.Sprintf("%s\n%s#%d", review.Author, issue.Repo, issue.Number)
				if _, ok := seen[key]; ok {
					continue
				}
				seen[key] = struct{}{}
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

func reviewCounts(review gh.Review, from, to time.Time) bool {
	if review.Author == "" || !inDateRange(review.SubmittedAt, from, to) {
		return false
	}
	switch strings.ToUpper(review.State) {
	case "APPROVED", "CHANGES_REQUESTED", "COMMENTED":
		return true
	default:
		return false
	}
}
