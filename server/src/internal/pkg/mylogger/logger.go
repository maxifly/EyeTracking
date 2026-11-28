package mylogger

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

func New(configuredLevel string) (*slog.Logger, error) {
	var level slog.Level
	switch strings.ToUpper(configuredLevel) {
	case "DEBUG":
		level = slog.LevelDebug
	case "INFO", "":
		level = slog.LevelInfo
	case "WARN", "WARNING":
		level = slog.LevelWarn
	case "ERROR":
		level = slog.LevelError
	default:
		return nil, fmt.Errorf("unsupported log level %q", configuredLevel)
	}

	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
	})
	return slog.New(handler), nil
}
