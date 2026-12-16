package gh

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestSearchCreatedRangeBisectsOverCap(t *testing.T) {
	var queries []string
	search := func(_ context.Context, query string) ([]Issue, int, error) {
		queries = append(queries, query)
		switch {
		case strings.Contains(query, "created:2024-01-01..2024-01-02"):
			return nil, 1001, nil
		case strings.Contains(query, "created:2024-01-01..2024-01-01"):
			return []Issue{{Number: 1, Author: "amy", Repo: "widgets"}}, 1, nil
		case strings.Contains(query, "created:2024-01-02..2024-01-02"):
			return []Issue{{Number: 2, Author: "bob", Repo: "widgets"}}, 1, nil
		default:
			t.Fatalf("unexpected query %s", query)
			return nil, 0, nil
		}
	}

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	items, err := searchCreatedRange(context.Background(), search, "is:pr org:acme", from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(queries) != 3 {
		t.Fatalf("queries = %v", queries)
	}
	if len(items) != 2 || items[0].Author != "amy" || items[1].Author != "bob" {
		t.Fatalf("items = %+v", items)
	}
}

func TestSearchCreatedRangeWarnsWhenOneDayExceedsCap(t *testing.T) {
	search := func(_ context.Context, query string) ([]Issue, int, error) {
		if !strings.Contains(query, "created:2024-01-01..2024-01-01") {
			t.Fatalf("query = %s", query)
		}
		return []Issue{{Number: 1, Author: "amy", Repo: "widgets"}}, 1001, nil
	}
	day := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	items, err := searchCreatedRange(context.Background(), search, "is:pr org:acme", day, day)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %+v", items)
	}
}

func TestSearchCreatedRangeDedupesSplitResults(t *testing.T) {
	search := func(_ context.Context, query string) ([]Issue, int, error) {
		item := Issue{Number: 1, Author: "amy", Repo: "widgets"}
		if strings.Contains(query, "created:2024-01-01..2024-01-02") {
			return nil, 1001, nil
		}
		return []Issue{item}, 1, nil
	}
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	items, err := searchCreatedRange(context.Background(), search, "is:pr org:acme", from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items = %+v", items)
	}
}
