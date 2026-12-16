package gh

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/go-github/v93/github"
)

// GitHub calls the GitHub REST and search APIs.
// The HTTP client has no overall timeout: pagination and rate-limit waits
// must be allowed to finish. Each API call uses the context it is given.
type GitHub struct {
	client *github.Client
}

// New returns a client authenticated with token.
// The HTTP client has no deadline of its own. Callers pass a context per
// request so a rate-limit wait is not aborted by a client-wide timeout.
func New(token string) (*GitHub, error) {
	client, err := github.NewClient(github.WithAuthToken(token))
	if err != nil {
		return nil, err
	}
	return &GitHub{client: client}, nil
}

// SearchIssues returns every issue matching query, following pagination.
func (g *GitHub) SearchIssues(ctx context.Context, query string) ([]Issue, error) {
	issues := []Issue{}
	page := 1
	for {
		slog.Debug("search issues", "query", query, "page", page)
		result, resp, err := g.searchIssuesPage(ctx, query, page)
		if err != nil {
			wait, retry := rateLimitWait(err, time.Now())
			if !retry {
				return nil, err
			}
			slog.Debug("rate limit", "wait", wait.String())
			time.Sleep(wait)
			continue
		}

		for _, item := range result.Issues {
			if item.GetUser().GetLogin() == "" {
				continue
			}
			issues = append(issues, Issue{
				Number: item.GetNumber(),
				Author: item.GetUser().GetLogin(),
				Repo:   repoName(item.GetRepositoryURL()),
			})
		}

		if resp == nil || resp.NextPage == 0 {
			break
		}
		page = resp.NextPage
	}
	return issues, nil
}

func (g *GitHub) searchIssuesPage(ctx context.Context, query string, page int) (*github.IssuesSearchResult, *github.Response, error) {
	return g.client.Search.Issues(ctx, query, &github.SearchOptions{
		ListOptions: github.ListOptions{
			Page:    page,
			PerPage: 100,
		},
	})
}

// ListReviews returns the first page of reviews on a pull request.
// Full pagination lands with the reviewers ranking.
func (g *GitHub) ListReviews(ctx context.Context, owner, repo string, number int) ([]Review, error) {
	for {
		reviews, _, err := g.client.PullRequests.ListReviews(ctx, owner, repo, number, &github.ListOptions{
			PerPage: 100,
		})
		if err != nil {
			wait, retry := rateLimitWait(err, time.Now())
			if !retry {
				return nil, err
			}
			slog.Debug("rate limit", "wait", wait.String())
			time.Sleep(wait)
			continue
		}

		out := make([]Review, 0, len(reviews))
		for _, review := range reviews {
			out = append(out, Review{Author: review.GetUser().GetLogin()})
		}
		return out, nil
	}
}

func repoName(repositoryURL string) string {
	const prefix = "https://api.github.com/repos/"
	rest := strings.TrimPrefix(repositoryURL, prefix)
	parts := strings.Split(rest, "/")
	if len(parts) < 2 {
		return rest
	}
	return parts[len(parts)-1]
}

// newTestClient points a GitHub client at baseURL.
func newTestClient(httpClient *http.Client, baseURL string) (*GitHub, error) {
	client, err := github.NewClient(
		github.WithHTTPClient(httpClient),
		github.WithURLs(&baseURL, &baseURL),
	)
	if err != nil {
		return nil, err
	}
	return &GitHub{client: client}, nil
}
