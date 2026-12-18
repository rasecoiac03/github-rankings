package gh

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/go-github/v93/github"
)

// ListOrgRepos returns the repositories in the organization.
func (g *GitHub) ListOrgRepos(ctx context.Context, org string) ([]Repo, error) {
	repos := []Repo{}
	page := 1
	for {
		slog.Debug("list org repos", "org", org, "page", page)
		found, err := call(ctx, func() (repoPage, error) {
			list, resp, err := g.client.Repositories.ListByOrg(ctx, org, &github.RepositoryListByOrgOptions{
				Type: "all",
				ListOptions: github.ListOptions{
					Page:    page,
					PerPage: 100,
				},
			})
			if err != nil {
				return repoPage{}, err
			}
			return repoPage{repos: list, resp: resp}, nil
		})
		if err != nil {
			return nil, err
		}
		for _, repo := range found.repos {
			repos = append(repos, Repo{
				Name:     repo.GetName(),
				Language: repo.GetLanguage(),
				Archived: repo.GetArchived(),
				Fork:     repo.GetFork(),
			})
		}
		if found.resp == nil || found.resp.NextPage == 0 {
			break
		}
		page = found.resp.NextPage
	}
	return repos, nil
}

type repoPage struct {
	repos []*github.Repository
	resp  *github.Response
}

// SearchCommitsRange searches baseQuery with committer-date:from..to.
// The 1000-hit split is the same one used for issues.
func (g *GitHub) SearchCommitsRange(ctx context.Context, baseQuery string, from, to time.Time) ([]Commit, error) {
	return searchQualifiedRange(ctx, g.searchCommitPage, "committer-date", baseQuery, from, to, func(item Commit) string {
		return item.Repo + "#" + item.SHA
	})
}

func (g *GitHub) searchCommitPage(ctx context.Context, query string, page int) ([]Commit, int, int, error) {
	slog.Debug("search commits", "query", query, "page", page)
	found, err := call(ctx, func() (commitPage, error) {
		result, resp, err := g.client.Search.Commits(ctx, query, &github.SearchOptions{
			ListOptions: github.ListOptions{
				Page:    page,
				PerPage: searchPageSize,
			},
		})
		if err != nil {
			return commitPage{}, err
		}
		return commitPage{result: result, resp: resp}, nil
	})
	if err != nil {
		return nil, 0, 0, err
	}
	commits := []Commit{}
	total := 0
	if found.result != nil {
		total = found.result.GetTotal()
		for _, item := range found.result.Commits {
			repo := ""
			if item.GetRepository() != nil {
				repo = item.GetRepository().GetName()
			}
			commits = append(commits, Commit{
				SHA:  item.GetSHA(),
				Repo: repo,
			})
		}
	}
	next := 0
	if found.resp != nil && found.resp.NextPage <= maxSearchPages {
		next = found.resp.NextPage
	}
	return commits, total, next, nil
}

type commitPage struct {
	result *github.CommitsSearchResult
	resp   *github.Response
}
