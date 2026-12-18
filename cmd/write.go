package cmd

import (
	"fmt"
	"os"

	"github.com/rasecoiac03/github-rankings/internal/output"
	"github.com/rasecoiac03/github-rankings/internal/rank"
	"github.com/spf13/cobra"
)

func writeRanking(cmd *cobra.Command, column string, entries []rank.Entry) error {
	format, err := cmd.Flags().GetString("format")
	if err != nil {
		return err
	}
	path, err := cmd.Flags().GetString("output")
	if err != nil {
		return err
	}
	if cmd.Flags().Lookup("top") != nil {
		top, err := cmd.Flags().GetInt("top")
		if err != nil {
			return err
		}
		entries = rank.Top(entries, top)
	}
	if path == "" {
		return output.Write(os.Stdout, format, column, entries)
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create output file: %w", err)
	}
	writeErr := output.Write(file, format, column, entries)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}
