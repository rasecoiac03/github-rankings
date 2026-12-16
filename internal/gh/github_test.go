package gh

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchIssuesPaginates(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search/issues" {
			t.Errorf("path = %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		page := r.URL.Query().Get("page")
		if page == "" || page == "1" {
			w.Header().Set("Link", "<"+server.URL+"/search/issues?page=2&per_page=100>; rel=\"next\"")
			writeIssues(t, w, "amy", "https://api.github.com/repos/acme/widgets", 1)
			return
		}
		writeIssues(t, w, "bob", "https://api.github.com/repos/acme/gadgets", 2)
	}))
	t.Cleanup(server.Close)

	client, err := newTestClient(server.Client(), server.URL+"/")
	if err != nil {
		t.Fatal(err)
	}

	issues, err := client.SearchIssues(context.Background(), "org:acme is:pr")
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 2 {
		t.Fatalf("issues = %+v", issues)
	}
	if issues[0].Author != "amy" || issues[0].Repo != "widgets" || issues[0].Number != 1 {
		t.Fatalf("first = %+v", issues[0])
	}
	if issues[1].Author != "bob" || issues[1].Repo != "gadgets" || issues[1].Number != 2 {
		t.Fatalf("second = %+v", issues[1])
	}
}

func writeIssues(t *testing.T, w http.ResponseWriter, login, repoURL string, number int) {
	t.Helper()
	payload := map[string]any{
		"total_count":        2,
		"incomplete_results": false,
		"items": []map[string]any{
			{
				"number":         number,
				"user":           map[string]any{"login": login},
				"repository_url": repoURL,
			},
		},
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Errorf("encode: %v", err)
	}
}

func TestListReviewsPaginates(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/acme/widgets/pulls/7/reviews" {
			t.Errorf("path = %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		page := r.URL.Query().Get("page")
		if page == "" || page == "1" {
			w.Header().Set("Link", "<"+server.URL+"/repos/acme/widgets/pulls/7/reviews?page=2&per_page=100>; rel=\"next\"")
			writeReview(t, w, "amy")
			return
		}
		writeReview(t, w, "bob")
	}))
	t.Cleanup(server.Close)

	client, err := newTestClient(server.Client(), server.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	reviews, err := client.ListReviews(context.Background(), "acme", "widgets", 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(reviews) != 2 || reviews[0].Author != "amy" || reviews[1].Author != "bob" {
		t.Fatalf("reviews = %+v", reviews)
	}
}

func writeReview(t *testing.T, w http.ResponseWriter, login string) {
	t.Helper()
	payload := []map[string]any{
		{"user": map[string]any{"login": login}},
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Errorf("encode: %v", err)
	}
}

func TestRepoName(t *testing.T) {
	if got := repoName("https://api.github.com/repos/acme/widgets"); got != "widgets" {
		t.Fatalf("repo = %q", got)
	}
}
