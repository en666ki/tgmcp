package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

type Config struct {
	AppID      int
	AppHash    string
	SessionDir string
}

func (c Config) SessionPath() string {
	return filepath.Join(c.SessionDir, "session.json")
}

func Load() (Config, error) {
	appIDStr := os.Getenv("TELEGRAM_APP_ID")
	if appIDStr == "" {
		return Config{}, fmt.Errorf("TELEGRAM_APP_ID is required")
	}
	appID, err := strconv.Atoi(appIDStr)
	if err != nil {
		return Config{}, fmt.Errorf("TELEGRAM_APP_ID must be a number: %w", err)
	}

	appHash := os.Getenv("TELEGRAM_APP_HASH")
	if appHash == "" {
		return Config{}, fmt.Errorf("TELEGRAM_APP_HASH is required")
	}

	sessionDir := os.Getenv("MCPTG_SESSION_DIR")
	if sessionDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return Config{}, fmt.Errorf("cannot determine home directory: %w", err)
		}
		sessionDir = filepath.Join(home, ".mcptg")
	}

	if err := os.MkdirAll(sessionDir, 0o700); err != nil {
		return Config{}, fmt.Errorf("cannot create session directory: %w", err)
	}

	return Config{
		AppID:      appID,
		AppHash:    appHash,
		SessionDir: sessionDir,
	}, nil
}
