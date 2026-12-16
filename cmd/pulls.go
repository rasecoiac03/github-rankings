package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/go-github/v48/github"
	"github.com/rasecoiac03/github-rankings/common"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"golang.org/x/oauth2"
)

var (
	pullsCmd = &cobra.Command{
		Use:   "pulls",
		Short: "Get pull requests ranking",
		Long:  `Rank pull request authors in a GitHub organization.`,
		RunE:  pullsExecute,
	}

	org            string
	user           string
	dateRange      string
	includeReviews bool
)

func init() {
	pullsCmd.Flags().StringVar(&org, "org", "", "Github organization")
	pullsCmd.Flags().StringVar(&user, "user", "", "username")
	pullsCmd.Flags().StringVar(&dateRange, "date-range", "", "Date range, format: yyyy-MM-dd..yyyy-MM-dd")
	pullsCmd.Flags().BoolVar(&includeReviews, "get-reviews", false, "Log reviewers for each pull request")
	if err := pullsCmd.MarkFlagRequired("org"); err != nil {
		panic(err)
	}
	rootCmd.AddCommand(pullsCmd)
}

func pullsExecute(cmd *cobra.Command, args []string) error {
	if common.GetEnv("GH_TOKEN") == "" {
		return fmt.Errorf("GH_TOKEN is required")
	}

	var days []string
	if dateRange != "" {
		from, to, err := parseDateRange(dateRange)
		if err != nil {
			return err
		}
		days = eachDay(from, to)
	} else {
		days = []string{""}
	}

	ctx := context.Background()
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: common.GetEnv("GH_TOKEN")},
	)
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	pullRequests := []*github.Issue{}
	for _, day := range days {
		ps, err := getPullRequests(ctx, client, org, user, day)
		if err != nil {
			return err
		}
		pullRequests = append(pullRequests, ps...)
	}

	userPullRequestsCount := map[string]int{}
	relatedRepos := map[string]struct{}{}

	for _, p := range pullRequests {
		if p.User == nil || p.User.Login == nil {
			continue
		}
		userPullRequestsCount[*p.User.Login]++

		if p.RepositoryURL == nil {
			continue
		}
		repo := repoNameFromURL(org, *p.RepositoryURL)
		relatedRepos[repo] = struct{}{}

		if !includeReviews || p.Number == nil {
			continue
		}

		reviews, err := getPullRequestReviews(ctx, client, org, repo, *p.Number)
		if err != nil {
			return err
		}
		for _, review := range reviews {
			if review.User != nil && review.User.Login != nil {
				logrus.Debug("reviewed by", *review.User.Login)
			}
		}
	}

	users := sortedLogins(userPullRequestsCount)
	repos := make([]string, 0, len(relatedRepos))
	for repo := range relatedRepos {
		repos = append(repos, repo)
	}

	markdownRanking := renderMarkdownRanking(users, userPullRequestsCount)
	fmt.Fprintln(os.Stdout, markdownRanking)

	logrus.Debugf("related repos:\n%s", strings.Join(repos, "\n"))
	return nil
}

func getPullRequests(ctx context.Context, client *github.Client,
	org, author, dateQuery string) ([]*github.Issue, error) {
	pullRequests := []*github.Issue{}
	page := 1
	for {
		query := buildPullRequestQuery(org, author, dateQuery)
		logrus.Debugf("get pull requests query: %s", query)

		ps, resp, err := client.Search.Issues(ctx, query,
			&github.SearchOptions{
				ListOptions: github.ListOptions{
					Page:    page,
					PerPage: 100, // default 30, max 100
				},
			})
		if err != nil {
			wait, retry := rateLimitWait(err, time.Now())
			if !retry {
				return nil, err
			}
			logrus.Debugf("rate limit, waiting %s", wait)
			time.Sleep(wait)
			continue
		}

		pullRequests = append(pullRequests, ps.Issues...)

		if resp.NextPage <= 0 {
			break
		}
		page = resp.NextPage
	}

	return pullRequests, nil
}

func getPullRequestReviews(ctx context.Context, client *github.Client,
	org, repo string, number int) ([]*github.PullRequestReview, error) {
	reviews, _, err := client.PullRequests.ListReviews(ctx, org, repo, number, &github.ListOptions{
		PerPage: 100,
	})
	if err != nil {
		wait, retry := rateLimitWait(err, time.Now())
		if !retry {
			return nil, err
		}
		logrus.Debugf("rate limit, waiting %s", wait)
		time.Sleep(wait)
		return getPullRequestReviews(ctx, client, org, repo, number)
	}
	return reviews, nil
}
