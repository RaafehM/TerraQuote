package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
)

// LoadConfigFromEnv loads logging configuration from environment variables.
func LoadConfigFromEnv() Config {
	config := Config{
		Level:  slog.LevelInfo,
		Format: "text",
		Output: os.Stderr,
	}

	// Parse log level from environment.
	if levelStr := os.Getenv("TERRAQUOTE_LOG_LEVEL"); levelStr != "" {
		config.Level = ParseLevel(levelStr)
	}

	// Parse log format from environment.
	if formatStr := os.Getenv("TERRAQUOTE_LOG_FORMAT"); formatStr != "" {
		config.Format = formatStr
	}

	return config
}

// LoadConfigFromFlags creates a config from command-line flag values.
func LoadConfigFromFlags(level string, format string, output io.Writer) Config {
	config := Config{
		Level:  ParseLevel(level),
		Format: format,
		Output: output,
	}

	if config.Output == nil {
		config.Output = os.Stderr
	}

	return config
}

// String returns a string representation of the config.
func (c Config) String() string {
	return fmt.Sprintf("level=%s format=%s", c.Level, c.Format)
}
