package app

import (
	"strings"
	"testing"
)

func TestParseDateRange(t *testing.T) {
	from, to, err := parseDateRange("2024-01-01..2024-01-03")
	if err != nil {
		t.Fatalf("parseDateRange: %v", err)
	}
	if got := from.Format(dateLayout); got != "2024-01-01" {
		t.Fatalf("from = %s", got)
	}
	if got := to.Format(dateLayout); got != "2024-01-03" {
		t.Fatalf("to = %s", got)
	}

	cases := []string{
		"2024-01-01",
		"2024-01-01..",
		"..2024-01-01",
		"not-a-date..2024-01-01",
		"2024-01-03..2024-01-01",
	}
	for _, dateRange := range cases {
		t.Run(dateRange, func(t *testing.T) {
			if _, _, err := parseDateRange(dateRange); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestEachDayInclusive(t *testing.T) {
	from, to, err := parseDateRange("2024-01-01..2024-01-03")
	if err != nil {
		t.Fatal(err)
	}
	got := eachDay(from, to)
	want := []string{"2024-01-01", "2024-01-02", "2024-01-03"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("eachDay = %v, want %v", got, want)
	}

	same, _, err := parseDateRange("2024-05-01..2024-05-01")
	if err != nil {
		t.Fatal(err)
	}
	got = eachDay(same, same)
	if len(got) != 1 || got[0] != "2024-05-01" {
		t.Fatalf("single day = %v", got)
	}
}

func TestPullRequestQuery(t *testing.T) {
	got := pullRequestQuery("acme", "octocat", "2024-01-02")
	want := "NOT Snyk is:pr archived:false org:acme created:2024-01-02 author:octocat"
	if got != want {
		t.Fatalf("query = %q, want %q", got, want)
	}

	got = pullRequestQuery("acme", "", "")
	want = "NOT Snyk is:pr archived:false org:acme"
	if got != want {
		t.Fatalf("query = %q, want %q", got, want)
	}
}
