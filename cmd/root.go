package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/rasecoiac03/github-rankings/internal/config"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use: "github-rankings",
}

func init() {
	rootCmd.PersistentFlags().String("format", "markdown", "Output format: markdown, json, or csv")
	rootCmd.PersistentFlags().String("output", "", "Write the ranking to this file instead of stdout")
	rootCmd.PersistentFlags().Int("top", 0, "Keep this many rows. 0 keeps all of them")
}

func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	setupLogger(cfg.LogLevel)
	if err := rootCmd.ExecuteContext(ctx); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func setupLogger(level string) {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		lvl = slog.LevelInfo
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: lvl})))
}
