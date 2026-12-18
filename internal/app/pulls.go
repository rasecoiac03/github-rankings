package app

import (
	"context"
	"log/slog"

	"github.com/rasecoiac03/github-rankings/internal/gh"
	"github.com/rasecoiac03/github-rankings/internal/rank"
)

// PullsOptions selects which pull requests to rank.
type PullsOptions struct {
	Org       string
	User      string
	DateRange string
	Exclude   []string
}

// Pulls ranks pull request authors for an organization.
func Pulls(ctx context.Context, client gh.Client, opts PullsOptions) ([]rank.Entry, error) {
	issues, err := searchPullRequests(ctx, client, opts)
	if err != nil {
		return nil, err
	}

	counts := map[string]int{}
	for _, issue := range issues {
		if issue.Author == "" || excluded(issue.Author, opts.Exclude) {
			continue
		}
		counts[issue.Author]++
	}

	return rank.FromCounts(counts), nil
}

func searchPullRequests(ctx context.Context, client gh.Client, opts PullsOptions) ([]gh.Issue, error) {
	query := pullRequestQuery(opts.Org, opts.User, opts.Exclude)
	if opts.DateRange == "" {
		slog.Debug("get pull requests", "query", query)
		return client.SearchIssues(ctx, query)
	}

	from, to, err := parseDateRange(opts.DateRange)
	if err != nil {
		return nil, err
	}
	slog.Debug("get pull requests", "query", query, "from", from.Format(dateLayout), "to", to.Format(dateLayout))
	return client.SearchCreatedRange(ctx, query, from, to)
}
