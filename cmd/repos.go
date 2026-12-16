package cmd

import (
	"fmt"
	"os"

	"github.com/rasecoiac03/github-rankings/internal/app"
	"github.com/rasecoiac03/github-rankings/internal/output"
	"github.com/spf13/cobra"
)

var reposCmd = &cobra.Command{
	Use:   "repos",
	Short: "Rank repositories",
}

var reposLanguagesCmd = &cobra.Command{
	Use:   "languages",
	Short: "Rank repositories by primary language",
	RunE:  reposLanguagesExecute,
}

var reposActivityCmd = &cobra.Command{
	Use:   "activity",
	Short: "Rank repositories by commits in a date range",
	RunE:  reposActivityExecute,
}

func init() {
	reposLanguagesCmd.Flags().String("org", "", "Github organization")
	reposLanguagesCmd.Flags().Bool("include-archived", false, "Count archived repositories")
	if err := reposLanguagesCmd.MarkFlagRequired("org"); err != nil {
		panic(err)
	}

	reposActivityCmd.Flags().String("org", "", "Github organization")
	reposActivityCmd.Flags().String("date-range", "", "Date range, format: yyyy-MM-dd..yyyy-MM-dd")
	if err := reposActivityCmd.MarkFlagRequired("org"); err != nil {
		panic(err)
	}
	if err := reposActivityCmd.MarkFlagRequired("date-range"); err != nil {
		panic(err)
	}

	reposCmd.AddCommand(reposLanguagesCmd, reposActivityCmd)
	rootCmd.AddCommand(reposCmd)
}

func reposLanguagesExecute(cmd *cobra.Command, args []string) error {
	client, err := newGitHubClient()
	if err != nil {
		return err
	}
	org, err := cmd.Flags().GetString("org")
	if err != nil {
		return err
	}
	includeArchived, err := cmd.Flags().GetBool("include-archived")
	if err != nil {
		return err
	}

	entries, err := app.Languages(cmd.Context(), client, app.LanguagesOptions{
		Org:             org,
		IncludeArchived: includeArchived,
	})
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(os.Stdout, output.Markdown("language", entries)); err != nil {
		return err
	}
	return nil
}

func reposActivityExecute(cmd *cobra.Command, args []string) error {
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

	entries, err := app.Activity(cmd.Context(), client, app.ActivityOptions{
		Org:       org,
		DateRange: dateRange,
	})
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(os.Stdout, output.Markdown("repo", entries)); err != nil {
		return err
	}
	return nil
}
