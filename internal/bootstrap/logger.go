package bootstrap

import (
	"log/slog"
	"os"
)

// InitLogger sets up the global structured logger.
// Using slog (stdlib since Go 1.21) — no external library needed.
func InitLogger(env string) *slog.Logger {
	var handler slog.Handler

	if env == "production" {
		// JSON logs for log aggregators (Datadog, Loki, etc.)
		handler = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		// Human-readable for local dev
		handler = slog.NewTextHandler(os.Stdout, nil)
	}

	logger := slog.New(handler)
	slog.SetDefault(logger) // makes slog.Info(...) work globally
	return logger
}
