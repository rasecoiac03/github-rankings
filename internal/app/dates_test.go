package app

import "testing"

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

func TestPullRequestQuery(t *testing.T) {
	got := pullRequestQuery("acme", "octocat", []string{"snyk", " "})
	want := "is:pr archived:false org:acme -author:snyk author:octocat"
	if got != want {
		t.Fatalf("query = %q, want %q", got, want)
	}

	got = pullRequestQuery("acme", "", nil)
	want = "is:pr archived:false org:acme"
	if got != want {
		t.Fatalf("query = %q, want %q", got, want)
	}
}

func TestExcluded(t *testing.T) {
	if !excluded("Snyk", []string{"snyk"}) {
		t.Fatal("expected case-insensitive match")
	}
	if excluded("amy", []string{"snyk"}) {
		t.Fatal("amy should not be excluded")
	}
}
