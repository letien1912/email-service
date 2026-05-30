package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type AppConfig struct {
	Env      string         `mapstructure:"APP_ENV"`
	Server   ServerConfig   `mapstructure:",squash"`
	Database DatabaseConfig `mapstructure:",squash"`
	Email    EmailConfig    `mapstructure:",squash"`
}

type ServerConfig struct {
	Port int `mapstructure:"SERVER_PORT"`
}

type DatabaseConfig struct {
	URL string `mapstructure:"DATABASE_URL"`
}

type EmailConfig struct {
	SMTPFailureThreshold int `mapstructure:"SMTP_FAILURE_THRESHOLD"`
}

func Load() (*AppConfig, error) {
	configReader := viper.New()

	configReader.SetDefault("APP_ENV", "development")
	configReader.SetDefault("SERVER_PORT", 8080)
	configReader.SetDefault("SMTP_FAILURE_THRESHOLD", 3)

	configReader.SetConfigFile(".env")
	configReader.SetConfigType("env")

	if err := configReader.ReadInConfig(); err != nil {
		fmt.Printf("warn: .env not loaded (%v), falling back to system env\n", err)
	}

	configReader.AutomaticEnv()
	_ = configReader.BindEnv("APP_ENV")
	_ = configReader.BindEnv("SERVER_PORT")
	_ = configReader.BindEnv("DATABASE_URL")
	_ = configReader.BindEnv("SMTP_FAILURE_THRESHOLD")

	var cfg AppConfig
	if err := configReader.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("config: failed to unmarshal: %w", err)
	}

	if err := validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func validate(cfg *AppConfig) error {
	if cfg.Database.URL == "" {
		return fmt.Errorf("config: DATABASE_URL is required but not set")
	}

	if cfg.Server.Port < 1 || cfg.Server.Port > 65535 {
		return fmt.Errorf("config: SERVER_PORT must be between 1 and 65535")
	}

	if cfg.Email.SMTPFailureThreshold < 1 {
		return fmt.Errorf("config: SMTP_FAILURE_THRESHOLD must be at least 1")
	}

	return nil
}
