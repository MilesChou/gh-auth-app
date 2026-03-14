package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	GitHub       GitHubConfig       `yaml:"github"`
	Telegram     TelegramConfig     `yaml:"telegram"`
	Confirmation ConfirmationConfig `yaml:"confirmation"`
}

type GitHubConfig struct {
	AppID          int64             `yaml:"app_id"`
	PrivateKeyPath string            `yaml:"private_key_path"`
	InstallationID int64             `yaml:"installation_id"`
	Repositories   []string          `yaml:"repositories"`
	Permissions    map[string]string `yaml:"permissions"`
}

type TelegramConfig struct {
	BotToken string `yaml:"bot_token"`
	ChatID   int64  `yaml:"chat_id"`
}

type ConfirmationConfig struct {
	TimeoutSeconds int `yaml:"timeout_seconds"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	expanded := os.ExpandEnv(string(data))

	var cfg Config
	if err := yaml.Unmarshal([]byte(expanded), &cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	if cfg.Confirmation.TimeoutSeconds == 0 {
		cfg.Confirmation.TimeoutSeconds = 60
	}

	return &cfg, nil
}
