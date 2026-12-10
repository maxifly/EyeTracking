package mylogger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/natefinch/lumberjack"
)

func New(configuredLevel, filePath string) (*slog.Logger, io.Closer, error) {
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
		return nil, nil, fmt.Errorf("unsupported log level %q", configuredLevel)
	}

	var logFile io.Closer
	var output io.Writer = os.Stdout
	if filePath != "" {
		file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil {
			return nil, nil, fmt.Errorf("open log file %q: %w", filePath, err)
		}
		if err := file.Close(); err != nil {
			return nil, nil, fmt.Errorf("close log file %q: %w", filePath, err)
		}
		rotatingFile := &lumberjack.Logger{
			Filename:   filePath,
			MaxSize:    100,
			MaxBackups: 3,
			MaxAge:     28,
			Compress:   true,
		}
		logFile = rotatingFile
		output = io.MultiWriter(os.Stdout, rotatingFile)
	}

	handler := slog.NewTextHandler(output, &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
	})
	return slog.New(handler), logFile, nil
}
