package gh

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

const dateLayout = "2006-01-02"

// GitHub search returns at most 1000 hits. Page 11 is an error.
// https://docs.github.com/en/rest/search/search#about-search
const searchResultCap = 1000
const searchPageSize = 100
const maxSearchPages = searchResultCap / searchPageSize

type issueQuery func(ctx context.Context, query string) (items []Issue, total int, err error)

// pageQuery fetches one search page. nextPage is 0 when there is nothing further GitHub will return.
type pageQuery[T any] func(ctx context.Context, query string, page int) (items []T, total int, nextPage int, err error)

// SearchCreatedRange searches baseQuery with created:from..to.
// A total over 1000 splits the range when it covers more than one day.
func (g *GitHub) SearchCreatedRange(ctx context.Context, baseQuery string, from, to time.Time) ([]Issue, error) {
	return searchQualifiedRange(ctx, g.searchIssuePage, "created", baseQuery, from, to, func(item Issue) string {
		return fmt.Sprintf("%s#%d", item.Repo, item.Number)
	})
}

// SearchUpdatedRange searches baseQuery with updated:from..to.
// Used to find pull requests that were touched in the window, including ones opened earlier.
func (g *GitHub) SearchUpdatedRange(ctx context.Context, baseQuery string, from, to time.Time) ([]Issue, error) {
	return searchQualifiedRange(ctx, g.searchIssuePage, "updated", baseQuery, from, to, func(item Issue) string {
		return fmt.Sprintf("%s#%d", item.Repo, item.Number)
	})
}

func searchCreatedRange(ctx context.Context, search issueQuery, baseQuery string, from, to time.Time) ([]Issue, error) {
	return searchQualifiedRange(ctx, singlePage(search), "created", baseQuery, from, to, func(item Issue) string {
		return fmt.Sprintf("%s#%d", item.Repo, item.Number)
	})
}

func singlePage[T any](search func(context.Context, string) ([]T, int, error)) pageQuery[T] {
	return func(ctx context.Context, query string, page int) ([]T, int, int, error) {
		if page > 1 {
			return nil, 0, 0, nil
		}
		items, total, err := search(ctx, query)
		if err != nil {
			return nil, 0, 0, err
		}
		return items, total, 0, nil
	}
}

func searchQualifiedRange[T any](ctx context.Context, search pageQuery[T], qualifier, baseQuery string, from, to time.Time, key func(T) string) ([]T, error) {
	if from.After(to) {
		return nil, fmt.Errorf("date range start %s is after end %s", from.Format(dateLayout), to.Format(dateLayout))
	}
	return searchQualified(ctx, search, qualifier, baseQuery, from, to, key, map[string]struct{}{})
}

func searchQualified[T any](ctx context.Context, search pageQuery[T], qualifier, baseQuery string, from, to time.Time, key func(T) string, seen map[string]struct{}) ([]T, error) {
	query := fmt.Sprintf("%s %s:%s..%s", baseQuery, qualifier, from.Format(dateLayout), to.Format(dateLayout))
	leftTo, rightFrom, canSplit := splitDateRange(from, to)

	var items []T
	total := 0
	page := 1
	for {
		batch, pageTotal, next, err := search(ctx, query, page)
		if err != nil {
			return nil, err
		}
		total = pageTotal
		// Already over the cap. Split from this page; fetching the rest dies on page 11.
		if page == 1 && total > searchResultCap && canSplit {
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
		items = append(items, batch...)
		if next <= page || next > maxSearchPages || len(items) >= searchResultCap || page >= maxSearchPages {
			break
		}
		page = next
	}

	if total > searchResultCap {
		slog.Warn("search results truncated at GitHub's 1000 result cap", "query", query, "total", total, "returned", len(items))
	}
	return unseen(items, seen, key), nil
}

func collectSearchPages[T any](ctx context.Context, query string, search pageQuery[T]) ([]T, int, error) {
	var items []T
	total := 0
	page := 1
	for {
		batch, pageTotal, next, err := search(ctx, query, page)
		if err != nil {
			return nil, 0, err
		}
		total = pageTotal
		items = append(items, batch...)
		if next <= page || next > maxSearchPages || len(items) >= searchResultCap || page >= maxSearchPages {
			break
		}
		page = next
	}
	return items, total, nil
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
