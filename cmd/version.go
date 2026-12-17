package cmd

import (
	"fmt"

	"github.com/rasecoiac03/github-rankings/internal/version"
	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the build version",
	RunE: func(cmd *cobra.Command, args []string) error {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), version.Version)
		return err
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
