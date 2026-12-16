package config

import "os"

// Config is the process configuration read from the environment.
type Config struct {
	Token    string
	LogLevel string
}

// Load reads configuration when the command runs.
// LOG_LEVEL defaults to info. GH_TOKEN has no default.
func Load() Config {
	level := os.Getenv("LOG_LEVEL")
	if level == "" {
		level = "info"
	}
	return Config{
		Token:    os.Getenv("GH_TOKEN"),
		LogLevel: level,
	}
}
