package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Run("missing APP_ID", func(t *testing.T) {
		t.Setenv("TELEGRAM_APP_ID", "")
		t.Setenv("TELEGRAM_APP_HASH", "abc123")

		_, err := Load()
		if err == nil {
			t.Error("expected error for missing APP_ID")
		}
	})

	t.Run("non-numeric APP_ID", func(t *testing.T) {
		t.Setenv("TELEGRAM_APP_ID", "notanumber")
		t.Setenv("TELEGRAM_APP_HASH", "abc123")

		_, err := Load()
		if err == nil {
			t.Error("expected error for non-numeric APP_ID")
		}
	})

	t.Run("missing APP_HASH", func(t *testing.T) {
		t.Setenv("TELEGRAM_APP_ID", "12345")
		t.Setenv("TELEGRAM_APP_HASH", "")

		_, err := Load()
		if err == nil {
			t.Error("expected error for missing APP_HASH")
		}
	})

	t.Run("valid config with custom session dir", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("TELEGRAM_APP_ID", "12345")
		t.Setenv("TELEGRAM_APP_HASH", "abc123")
		t.Setenv("MCPTG_SESSION_DIR", dir)

		cfg, err := Load()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.AppID != 12345 {
			t.Errorf("AppID = %d, want 12345", cfg.AppID)
		}
		if cfg.AppHash != "abc123" {
			t.Errorf("AppHash = %q, want %q", cfg.AppHash, "abc123")
		}
		if cfg.SessionDir != dir {
			t.Errorf("SessionDir = %q, want %q", cfg.SessionDir, dir)
		}
	})

	t.Run("default session dir", func(t *testing.T) {
		dir := t.TempDir()
		defaultDir := filepath.Join(dir, ".mcptg")

		t.Setenv("TELEGRAM_APP_ID", "12345")
		t.Setenv("TELEGRAM_APP_HASH", "abc123")
		t.Setenv("MCPTG_SESSION_DIR", defaultDir)

		cfg, err := Load()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Verify directory was created
		info, err := os.Stat(cfg.SessionDir)
		if err != nil {
			t.Fatalf("session dir not created: %v", err)
		}
		if !info.IsDir() {
			t.Error("session dir is not a directory")
		}
	})

	t.Run("session path", func(t *testing.T) {
		cfg := Config{SessionDir: "/tmp/test"}
		want := "/tmp/test/session.json"
		if got := cfg.SessionPath(); got != want {
			t.Errorf("SessionPath() = %q, want %q", got, want)
		}
	})
}
