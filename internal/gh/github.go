package gh

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/go-github/v93/github"
)

// GitHub talks to the REST API. There is no client timeout: a rate-limit
// sleep has to be allowed to finish. Cancel via the request context.
type GitHub struct {
	client *github.Client
}

// New returns a client authenticated with token.
func New(token string) (*GitHub, error) {
	client, err := github.NewClient(github.WithAuthToken(token))
	if err != nil {
		return nil, err
	}
	return &GitHub{client: client}, nil
}

// SearchIssues returns issues matching query. Pages past the first 1000 hits are not requested.
func (g *GitHub) SearchIssues(ctx context.Context, query string) ([]Issue, error) {
	issues, _, err := collectSearchPages(ctx, query, g.searchIssuePage)
	return issues, err
}

type searchPage struct {
	result *github.IssuesSearchResult
	resp   *github.Response
}

func (g *GitHub) searchIssuePage(ctx context.Context, query string, page int) ([]Issue, int, int, error) {
	slog.Debug("search issues", "query", query, "page", page)
	found, err := call(ctx, func() (searchPage, error) {
		result, resp, err := g.searchIssuesPage(ctx, query, page)
		if err != nil {
			return searchPage{}, err
		}
		return searchPage{result: result, resp: resp}, nil
	})
	if err != nil {
		return nil, 0, 0, err
	}

	issues := []Issue{}
	total := 0
	if found.result != nil {
		total = found.result.GetTotal()
		for _, item := range found.result.Issues {
			if item.GetUser().GetLogin() == "" {
				continue
			}
			issues = append(issues, Issue{
				Number:    item.GetNumber(),
				Author:    item.GetUser().GetLogin(),
				Repo:      repoName(item.GetRepositoryURL()),
				CreatedAt: item.GetCreatedAt().Time,
			})
		}
	}
	next := 0
	if found.resp != nil && found.resp.NextPage <= maxSearchPages {
		next = found.resp.NextPage
	}
	return issues, total, next, nil
}

func (g *GitHub) searchIssuesPage(ctx context.Context, query string, page int) (*github.IssuesSearchResult, *github.Response, error) {
	return g.client.Search.Issues(ctx, query, &github.SearchOptions{
		ListOptions: github.ListOptions{
			Page:    page,
			PerPage: searchPageSize,
		},
	})
}

// ListReviews returns the reviews on a pull request.
func (g *GitHub) ListReviews(ctx context.Context, owner, repo string, number int) ([]Review, error) {
	out := []Review{}
	page := 1
	for {
		found, err := call(ctx, func() (reviewPage, error) {
			reviews, resp, err := g.client.PullRequests.ListReviews(ctx, owner, repo, number, &github.ListOptions{
				Page:    page,
				PerPage: 100,
			})
			if err != nil {
				return reviewPage{}, err
			}
			return reviewPage{reviews: reviews, resp: resp}, nil
		})
		if err != nil {
			return nil, err
		}
		for _, review := range found.reviews {
			out = append(out, Review{
				Author:      review.GetUser().GetLogin(),
				State:       review.GetState(),
				SubmittedAt: review.GetSubmittedAt().Time,
			})
		}
		if found.resp == nil || found.resp.NextPage == 0 {
			break
		}
		page = found.resp.NextPage
	}
	return out, nil
}

type reviewPage struct {
	reviews []*github.PullRequestReview
	resp    *github.Response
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
