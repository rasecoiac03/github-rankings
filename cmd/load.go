package cmd

import (
	"fmt"
	"os"

	"github.com/rasecoiac03/github-rankings/internal/app"
	"github.com/rasecoiac03/github-rankings/internal/output"
	"github.com/rasecoiac03/github-rankings/internal/rank"
	"github.com/spf13/cobra"
)

var loadCmd = &cobra.Command{
	Use:   "load",
	Short: "Measure time to first review",
	Long:  `Measure how long pull requests opened in a date range waited for a first review.`,
	RunE:  loadExecute,
}

func init() {
	loadCmd.Flags().String("org", "", "Github organization")
	loadCmd.Flags().String("date-range", "", "Date range, format: yyyy-MM-dd..yyyy-MM-dd")
	loadCmd.Flags().StringSlice("exclude", []string{"snyk"}, "logins to exclude")
	if err := loadCmd.MarkFlagRequired("org"); err != nil {
		panic(err)
	}
	if err := loadCmd.MarkFlagRequired("date-range"); err != nil {
		panic(err)
	}
	rootCmd.AddCommand(loadCmd)
}

func loadExecute(cmd *cobra.Command, args []string) error {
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

	report, err := app.Load(cmd.Context(), client, app.LoadOptions{
		Org:       org,
		DateRange: dateRange,
		Exclude:   exclude,
	})
	if err != nil {
		return err
	}
	if cmd.Flags().Lookup("top") != nil {
		top, err := cmd.Flags().GetInt("top")
		if err != nil {
			return err
		}
		report.FirstReviewers = rank.Top(report.FirstReviewers, top)
	}
	return writeLoad(cmd, output.LoadReport{
		Opened:         report.Opened,
		Reviewed:       report.Reviewed,
		Waiting:        report.Waiting,
		MedianHours:    report.MedianHours,
		P90Hours:       report.P90Hours,
		TopTwoShare:    report.TopTwoShare,
		FirstReviewers: report.FirstReviewers,
	})
}

func writeLoad(cmd *cobra.Command, report output.LoadReport) error {
	format, err := cmd.Flags().GetString("format")
	if err != nil {
		return err
	}
	path, err := cmd.Flags().GetString("output")
	if err != nil {
		return err
	}
	if path == "" {
		return output.WriteLoad(os.Stdout, format, report)
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create output file: %w", err)
	}
	writeErr := output.WriteLoad(file, format, report)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}
