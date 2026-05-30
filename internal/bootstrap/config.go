package bootstrap

import (
	"log/slog"

	"github.com/letien1912/email-service/internal/config"
)

func LoadConfig() *config.AppConfig {
	cfg, err := config.Load()
	if err != nil {
		// Fatal here is correct: bad config = service must not start
		slog.Error("Failed to load config", "error", err)
		panic(err) // or os.Exit(1) — your call
	}

	slog.Info("Config loaded",
		"env", cfg.App.Env,
		"port", cfg.Server.Port,
	)

	return cfg
}
