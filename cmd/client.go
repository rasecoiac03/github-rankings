package cmd

import (
	"fmt"

	"github.com/rasecoiac03/github-rankings/internal/config"
	"github.com/rasecoiac03/github-rankings/internal/gh"
)

func newGitHubClient() (*gh.GitHub, error) {
	cfg := config.Load()
	if cfg.Token == "" {
		return nil, fmt.Errorf("GH_TOKEN is required")
	}
	return gh.New(cfg.Token)
}
