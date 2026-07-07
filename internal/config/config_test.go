package config

import (
	"strings"
	"testing"
)

func setRequiredEnv(t *testing.T) {
	t.Helper()

	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_PORT", "8080")
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "3306")
	t.Setenv("DB_USER", "user")
	t.Setenv("DB_PASSWORD", "password")
	t.Setenv("DB_NAME", "llmexpensetracker")
	t.Setenv("LLM_PROVIDER", "openai")
	t.Setenv("SHORTCUT_API_TOKEN", "test-shortcut-token")
}

func TestLoadFromEnvDefaultsTelegramDisabled(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("TELEGRAM_ENABLED", "")
	t.Setenv("TELEGRAM_BOT_TOKEN", "")
	t.Setenv("TELEGRAM_CHAT_ID", "")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv() error = %v", err)
	}

	if cfg.TelegramEnabled {
		t.Fatal("TelegramEnabled = true, want false")
	}
}

func TestLoadFromEnvAllowsDisabledTelegramWithoutTokenOrChatID(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("TELEGRAM_ENABLED", "false")
	t.Setenv("TELEGRAM_BOT_TOKEN", "")
	t.Setenv("TELEGRAM_CHAT_ID", "")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv() error = %v", err)
	}

	if cfg.TelegramEnabled {
		t.Fatal("TelegramEnabled = true, want false")
	}
}

func TestLoadFromEnvRequiresTelegramTokenWhenEnabled(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("TELEGRAM_ENABLED", "true")
	t.Setenv("TELEGRAM_BOT_TOKEN", "")
	t.Setenv("TELEGRAM_CHAT_ID", "123")

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatal("LoadFromEnv() error = nil, want missing TELEGRAM_BOT_TOKEN error")
	}
	if !strings.Contains(err.Error(), "TELEGRAM_BOT_TOKEN is required when TELEGRAM_ENABLED=true") {
		t.Fatalf("LoadFromEnv() error = %q", err)
	}
}

func TestLoadFromEnvRequiresTelegramChatIDWhenEnabled(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("TELEGRAM_ENABLED", "true")
	t.Setenv("TELEGRAM_BOT_TOKEN", "token")
	t.Setenv("TELEGRAM_CHAT_ID", "")

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatal("LoadFromEnv() error = nil, want missing TELEGRAM_CHAT_ID error")
	}
	if !strings.Contains(err.Error(), "TELEGRAM_CHAT_ID is required when TELEGRAM_ENABLED=true") {
		t.Fatalf("LoadFromEnv() error = %q", err)
	}
}

func TestLoadFromEnvRequiresShortcutAPIToken(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("SHORTCUT_API_TOKEN", "")

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatal("LoadFromEnv() error = nil, want missing SHORTCUT_API_TOKEN error")
	}
	if !strings.Contains(err.Error(), "required environment variable SHORTCUT_API_TOKEN is missing") {
		t.Fatalf("LoadFromEnv() error = %q", err)
	}
}
