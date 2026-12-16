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
	if from.After(to) {
		return nil, fmt.Errorf("date range start %s is after end %s", from.Format(dateLayout), to.Format(dateLayout))
	}
	return searchRange(ctx, search, baseQuery, from, to, map[string]struct{}{})
}

func searchRange(ctx context.Context, search issueQuery, baseQuery string, from, to time.Time, seen map[string]struct{}) ([]Issue, error) {
	query := fmt.Sprintf("%s created:%s..%s", baseQuery, from.Format(dateLayout), to.Format(dateLayout))
	items, total, err := search(ctx, query)
	if err != nil {
		return nil, err
	}

	leftTo, rightFrom, canSplit := splitDateRange(from, to)
	if total > searchResultCap && canSplit {
		slog.Debug("search exceeded result cap, splitting range", "query", query, "total", total)
		left, err := searchRange(ctx, search, baseQuery, from, leftTo, seen)
		if err != nil {
			return nil, err
		}
		right, err := searchRange(ctx, search, baseQuery, rightFrom, to, seen)
		if err != nil {
			return nil, err
		}
		return append(left, right...), nil
	}

	if total > searchResultCap {
		slog.Warn("search results truncated at GitHub's 1000 result cap", "query", query, "total", total, "returned", len(items))
	}
	return unseen(items, seen), nil
}

func splitDateRange(from, to time.Time) (time.Time, time.Time, bool) {
	days := int(to.Sub(from).Hours() / 24)
	if days < 1 {
		return time.Time{}, time.Time{}, false
	}
	mid := from.AddDate(0, 0, days/2)
	return mid, mid.AddDate(0, 0, 1), true
}

func unseen(items []Issue, seen map[string]struct{}) []Issue {
	out := make([]Issue, 0, len(items))
	for _, item := range items {
		key := fmt.Sprintf("%s#%d", item.Repo, item.Number)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, item)
	}
	return out
}
