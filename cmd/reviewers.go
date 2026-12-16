package cmd

import (
	"fmt"
	"os"

	"github.com/rasecoiac03/github-rankings/internal/app"
	"github.com/rasecoiac03/github-rankings/internal/output"
	"github.com/spf13/cobra"
)

var reviewersCmd = &cobra.Command{
	Use:   "reviewers",
	Short: "Rank pull request reviewers",
	Long:  `Rank people by how many reviews they left on pull requests in a date range.`,
	RunE:  reviewersExecute,
}

func init() {
	reviewersCmd.Flags().String("org", "", "Github organization")
	reviewersCmd.Flags().String("date-range", "", "Date range, format: yyyy-MM-dd..yyyy-MM-dd")
	reviewersCmd.Flags().StringSlice("exclude", []string{"snyk"}, "logins to exclude")
	reviewersCmd.Flags().Bool("exclude-author", false, "Skip reviews left by the pull request author")
	if err := reviewersCmd.MarkFlagRequired("org"); err != nil {
		panic(err)
	}
	if err := reviewersCmd.MarkFlagRequired("date-range"); err != nil {
		panic(err)
	}
	rootCmd.AddCommand(reviewersCmd)
}

func reviewersExecute(cmd *cobra.Command, args []string) error {
	client, err := newGitHubClient()
	if err != nil {
		return err
	}

	org, err := cmd.Flags().GetString("org")
	if err != nil {
		return err
	}
	dateRange, err := cmd.Flags().GetString("date-range")
	if err != nil {
		return err
	}
	exclude, err := cmd.Flags().GetStringSlice("exclude")
	if err != nil {
		return err
	}
	excludeAuthor, err := cmd.Flags().GetBool("exclude-author")
	if err != nil {
		return err
	}

	entries, err := app.Reviewers(cmd.Context(), client, app.ReviewersOptions{
		Org:           org,
		DateRange:     dateRange,
		Exclude:       exclude,
		ExcludeAuthor: excludeAuthor,
	})
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(os.Stdout, output.Markdown("user", entries)); err != nil {
		return err
	}
	return nil
}
