package config

import "os"

// Config is what the process read from the environment.
type Config struct {
	Token    string
	LogLevel string
}

// Load reads GH_TOKEN and LOG_LEVEL. LOG_LEVEL defaults to info.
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
