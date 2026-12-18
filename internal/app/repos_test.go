package app

import (
	"context"
	"strings"
	"testing"

	"github.com/rasecoiac03/github-rankings/internal/gh"
)

func TestLanguagesSkipsArchivedByDefault(t *testing.T) {
	fake := &fakeClient{repos: []gh.Repo{
		{Name: "widgets", Language: "Go"},
		{Name: "gadgets", Language: "Go"},
		{Name: "notes", Language: ""},
		{Name: "old", Language: "TypeScript", Archived: true},
		{Name: "mirror", Language: "Go", Fork: true},
	}}

	entries, err := Languages(context.Background(), fake, LanguagesOptions{Org: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Name != "Go" || entries[0].Count != 2 || entries[1].Name != "Unknown" || entries[1].Count != 1 {
		t.Fatalf("entries = %+v", entries)
	}

	entries, err = Languages(context.Background(), fake, LanguagesOptions{Org: "acme", IncludeArchived: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 || entries[1].Name != "TypeScript" {
		t.Fatalf("with archived = %+v", entries)
	}

	entries, err = Languages(context.Background(), fake, LanguagesOptions{Org: "acme", IncludeForks: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Name != "Go" || entries[0].Count != 3 {
		t.Fatalf("with forks = %+v", entries)
	}
}

func TestActivityRanksReposByCommits(t *testing.T) {
	fake := &fakeClient{commits: []gh.Commit{
		{SHA: "a", Repo: "widgets"},
		{SHA: "b", Repo: "widgets"},
		{SHA: "c", Repo: "gadgets"},
		{SHA: "d", Repo: ""},
	}}

	entries, err := Activity(context.Background(), fake, ActivityOptions{
		Org:       "acme",
		DateRange: "2024-01-01..2024-01-31",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Name != "widgets" || entries[0].Count != 2 || entries[1].Name != "gadgets" || entries[1].Count != 1 {
		t.Fatalf("entries = %+v", entries)
	}
	if len(fake.calls) != 1 || !strings.Contains(fake.calls[0], "fork:false") {
		t.Fatalf("calls = %v", fake.calls)
	}
}

func TestActivityRequiresDateRange(t *testing.T) {
	_, err := Activity(context.Background(), &fakeClient{}, ActivityOptions{Org: "acme", DateRange: "2024-02-01..2024-01-01"})
	if err == nil {
		t.Fatal("expected error")
	}
}
