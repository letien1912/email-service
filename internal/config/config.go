package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type AppConfig struct {
	Server   ServerConfig
	Database DatabaseConfig
	App      AppMeta
}

type ServerConfig struct {
	Port int
}

type DatabaseConfig struct {
	URL string
}

type AppMeta struct {
	Env string
}

func Load() (*AppConfig, error) {
	// 1. Defaults
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("app.env", "development")

	// 2. Read .env file — use SetConfigFile OR AddConfigPath, not both
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")

	// 3. Single ReadInConfig call
	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("warn: .env not loaded (%v), falling back to system env\n", err)
	}

	// 4. Bind env vars
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()
	_ = viper.BindEnv("database.url", "DATABASE_URL")

	// 5. Unmarshal
	var cfg AppConfig
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("config: failed to unmarshal: %w", err)
	}

	// 6. Validate
	if cfg.Database.URL == "" {
		return nil, fmt.Errorf("config: DATABASE_URL is required but not set")
	}

	return &cfg, nil
}
