package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("GH_TOKEN", "")
	t.Setenv("LOG_LEVEL", "")

	cfg := Load()
	if cfg.Token != "" {
		t.Fatalf("token = %q", cfg.Token)
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("level = %q", cfg.LogLevel)
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("GH_TOKEN", "token")
	t.Setenv("LOG_LEVEL", "debug")

	cfg := Load()
	if cfg.Token != "token" || cfg.LogLevel != "debug" {
		t.Fatalf("cfg = %+v", cfg)
	}
}
