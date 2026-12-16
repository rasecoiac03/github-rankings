package cmd

import (
	"fmt"
	"os"

	"github.com/rasecoiac03/github-rankings/internal/app"
	"github.com/rasecoiac03/github-rankings/internal/config"
	"github.com/rasecoiac03/github-rankings/internal/gh"
	"github.com/rasecoiac03/github-rankings/internal/output"
	"github.com/spf13/cobra"
)

var pullsCmd = &cobra.Command{
	Use:   "pulls",
	Short: "Get pull requests ranking",
	Long:  `Rank pull request authors in a GitHub organization.`,
	RunE:  pullsExecute,
}

func init() {
	pullsCmd.Flags().String("org", "", "Github organization")
	pullsCmd.Flags().String("user", "", "username")
	pullsCmd.Flags().String("date-range", "", "Date range, format: yyyy-MM-dd..yyyy-MM-dd")
	pullsCmd.Flags().Bool("get-reviews", false, "Log reviewers for each pull request")
	if err := pullsCmd.MarkFlagRequired("org"); err != nil {
		panic(err)
	}
	rootCmd.AddCommand(pullsCmd)
}

func pullsExecute(cmd *cobra.Command, args []string) error {
	cfg := config.Load()
	if cfg.Token == "" {
		return fmt.Errorf("GH_TOKEN is required")
	}

	org, err := cmd.Flags().GetString("org")
	if err != nil {
		return err
	}
	user, err := cmd.Flags().GetString("user")
	if err != nil {
		return err
	}
	dateRange, err := cmd.Flags().GetString("date-range")
	if err != nil {
		return err
	}
	includeReviews, err := cmd.Flags().GetBool("get-reviews")
	if err != nil {
		return err
	}

	client, err := gh.New(cfg.Token)
	if err != nil {
		return err
	}

	entries, err := app.Pulls(cmd.Context(), client, app.PullsOptions{
		Org:            org,
		User:           user,
		DateRange:      dateRange,
		IncludeReviews: includeReviews,
	})
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintln(os.Stdout, output.Markdown("user", entries)); err != nil {
		return err
	}
	return nil
}
