package app

import (
	"context"
	"log/slog"

	"github.com/rasecoiac03/github-rankings/internal/gh"
	"github.com/rasecoiac03/github-rankings/internal/rank"
)

// PullsOptions selects which pull requests to rank.
type PullsOptions struct {
	Org            string
	User           string
	DateRange      string
	IncludeReviews bool
}

// Pulls ranks pull request authors for an organization.
func Pulls(ctx context.Context, client gh.Client, opts PullsOptions) ([]rank.Entry, error) {
	days, err := searchDays(opts.DateRange)
	if err != nil {
		return nil, err
	}

	counts := map[string]int{}
	for _, day := range days {
		query := pullRequestQuery(opts.Org, opts.User, day)
		slog.Debug("get pull requests", "query", query)

		issues, err := client.SearchIssues(ctx, query)
		if err != nil {
			return nil, err
		}
		for _, issue := range issues {
			if issue.Author == "" {
				continue
			}
			counts[issue.Author]++
			if !opts.IncludeReviews || issue.Repo == "" || issue.Number == 0 {
				continue
			}
			reviews, err := client.ListReviews(ctx, opts.Org, issue.Repo, issue.Number)
			if err != nil {
				return nil, err
			}
			for _, review := range reviews {
				if review.Author != "" {
					slog.Debug("reviewed by", "user", review.Author)
				}
			}
		}
	}

	return rank.FromCounts(counts), nil
}

func searchDays(dateRange string) ([]string, error) {
	if dateRange == "" {
		return []string{""}, nil
	}
	from, to, err := parseDateRange(dateRange)
	if err != nil {
		return nil, err
	}
	return eachDay(from, to), nil
}
