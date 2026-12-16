package gh

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

const dateLayout = "2006-01-02"

// searchResultCap is the most matches one GitHub search query will return.
// Totals above this are incomplete unless the query is split into a smaller range.
// https://docs.github.com/en/rest/search/search#about-search
const searchResultCap = 1000

type issueQuery func(ctx context.Context, query string) (items []Issue, total int, err error)

// SearchCreatedRange searches baseQuery with created:from..to.
// When GitHub reports more than 1000 matches and the range covers more than
// one day, the range is split in half and both halves are searched again.
func (g *GitHub) SearchCreatedRange(ctx context.Context, baseQuery string, from, to time.Time) ([]Issue, error) {
	return searchCreatedRange(ctx, g.searchAll, baseQuery, from, to)
}

func searchCreatedRange(ctx context.Context, search issueQuery, baseQuery string, from, to time.Time) ([]Issue, error) {
	return searchQualifiedRange(ctx, search, "created", baseQuery, from, to, func(item Issue) string {
		return fmt.Sprintf("%s#%d", item.Repo, item.Number)
	})
}

func searchQualifiedRange[T any](ctx context.Context, search func(context.Context, string) ([]T, int, error), qualifier, baseQuery string, from, to time.Time, key func(T) string) ([]T, error) {
	if from.After(to) {
		return nil, fmt.Errorf("date range start %s is after end %s", from.Format(dateLayout), to.Format(dateLayout))
	}
	return searchQualified(ctx, search, qualifier, baseQuery, from, to, key, map[string]struct{}{})
}

func searchQualified[T any](ctx context.Context, search func(context.Context, string) ([]T, int, error), qualifier, baseQuery string, from, to time.Time, key func(T) string, seen map[string]struct{}) ([]T, error) {
	query := fmt.Sprintf("%s %s:%s..%s", baseQuery, qualifier, from.Format(dateLayout), to.Format(dateLayout))
	items, total, err := search(ctx, query)
	if err != nil {
		return nil, err
	}

	leftTo, rightFrom, canSplit := splitDateRange(from, to)
	if total > searchResultCap && canSplit {
		slog.Debug("search exceeded result cap, splitting range", "query", query, "total", total)
		left, err := searchQualified(ctx, search, qualifier, baseQuery, from, leftTo, key, seen)
		if err != nil {
			return nil, err
		}
		right, err := searchQualified(ctx, search, qualifier, baseQuery, rightFrom, to, key, seen)
		if err != nil {
			return nil, err
		}
		return append(left, right...), nil
	}

	if total > searchResultCap {
		slog.Warn("search results truncated at GitHub's 1000 result cap", "query", query, "total", total, "returned", len(items))
	}
	return unseen(items, seen, key), nil
}

func splitDateRange(from, to time.Time) (time.Time, time.Time, bool) {
	days := int(to.Sub(from).Hours() / 24)
	if days < 1 {
		return time.Time{}, time.Time{}, false
	}
	mid := from.AddDate(0, 0, days/2)
	return mid, mid.AddDate(0, 0, 1), true
}

func unseen[T any](items []T, seen map[string]struct{}, key func(T) string) []T {
	out := make([]T, 0, len(items))
	for _, item := range items {
		id := key(item)
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, item)
	}
	return out
}
