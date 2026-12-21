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
	loadCmd.Flags().Bool("compare", false, "Also measure the previous window of the same length")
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

	compare, err := cmd.Flags().GetBool("compare")
	if err != nil {
		return err
	}
	opts := app.LoadOptions{Org: org, DateRange: dateRange, Exclude: exclude}
	if !compare {
		report, err := app.Load(cmd.Context(), client, opts)
		if err != nil {
			return err
		}
		trimmed, err := trimLoad(cmd, report)
		if err != nil {
			return err
		}
		return writeLoad(cmd, trimmed)
	}
	both, err := app.CompareLoad(cmd.Context(), client, opts)
	if err != nil {
		return err
	}
	current, err := trimLoad(cmd, both.Current)
	if err != nil {
		return err
	}
	previous, err := trimLoad(cmd, both.Previous)
	if err != nil {
		return err
	}
	return writeLoadCompare(cmd, output.LoadCompare{
		Current:  current,
		Previous: previous,
		PrevFrom: both.PrevFrom,
		PrevTo:   both.PrevTo,
	})
}

func trimLoad(cmd *cobra.Command, report app.LoadReport) (output.LoadReport, error) {
	if cmd.Flags().Lookup("top") != nil {
		top, err := cmd.Flags().GetInt("top")
		if err != nil {
			return output.LoadReport{}, err
		}
		report.FirstReviewers = rank.Top(report.FirstReviewers, top)
	}
	return output.LoadReport{
		Opened:         report.Opened,
		Reviewed:       report.Reviewed,
		Waiting:        report.Waiting,
		MedianHours:    report.MedianHours,
		P90Hours:       report.P90Hours,
		TopTwoShare:    report.TopTwoShare,
		FirstReviewers: report.FirstReviewers,
	}, nil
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

func writeLoadCompare(cmd *cobra.Command, report output.LoadCompare) error {
	format, err := cmd.Flags().GetString("format")
	if err != nil {
		return err
	}
	path, err := cmd.Flags().GetString("output")
	if err != nil {
		return err
	}
	if path == "" {
		return output.WriteLoadCompare(os.Stdout, format, report)
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create output file: %w", err)
	}
	writeErr := output.WriteLoadCompare(file, format, report)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}
