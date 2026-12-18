package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/rasecoiac03/github-rankings/internal/gh"
	"github.com/rasecoiac03/github-rankings/internal/rank"
)

const unknownLanguage = "Unknown"

// LanguagesOptions selects which repositories to count by language.
type LanguagesOptions struct {
	Org             string
	IncludeArchived bool
	IncludeForks    bool
}

// Languages ranks primary languages by how many repositories use them.
func Languages(ctx context.Context, client gh.Client, opts LanguagesOptions) ([]rank.Entry, error) {
	slog.Debug("list repositories", "org", opts.Org)
	repos, err := client.ListOrgRepos(ctx, opts.Org)
	if err != nil {
		return nil, err
	}

	counts := map[string]int{}
	for _, repo := range repos {
		if repo.Archived && !opts.IncludeArchived {
			continue
		}
		if repo.Fork && !opts.IncludeForks {
			continue
		}
		language := repo.Language
		if language == "" {
			language = unknownLanguage
		}
		counts[language]++
	}
	return rank.FromCounts(counts), nil
}

// ActivityOptions selects the window for commit frequency.
type ActivityOptions struct {
	Org       string
	DateRange string
}

// Activity ranks repositories by commits in the date range.
func Activity(ctx context.Context, client gh.Client, opts ActivityOptions) ([]rank.Entry, error) {
	from, to, err := parseDateRange(opts.DateRange)
	if err != nil {
		return nil, err
	}
	query := fmt.Sprintf("org:%s fork:false", opts.Org)
	slog.Debug("search commits", "query", query, "from", from.Format(dateLayout), "to", to.Format(dateLayout))
	commits, err := client.SearchCommitsRange(ctx, query, from, to)
	if err != nil {
		return nil, err
	}

	counts := map[string]int{}
	for _, commit := range commits {
		if commit.Repo == "" {
			continue
		}
		counts[commit.Repo]++
	}
	return rank.FromCounts(counts), nil
}
