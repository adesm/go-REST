package logger

import (
	"log/slog"
	"os"
)

// Setup initializes the global slog logger.
func Setup(env string) {
	var handler slog.Handler

	opts := &slog.HandlerOptions{
		AddSource: true, // Includes file and line number
	}

	if env == "production" {
		// JSON format for production (easier for log aggregators like Datadog/ELK)
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		// Text format for development (easier to read for humans)
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	logger := slog.New(handler)
	slog.SetDefault(logger)
}
