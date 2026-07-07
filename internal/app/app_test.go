package app

import (
	"testing"

	"github.com/aididalam/llmexpensetracker/internal/config"
)

func TestNewTelegramHandlerSkipsWhenDisabled(t *testing.T) {
	handler, err := newTelegramHandler(&config.Config{TelegramEnabled: false}, nil, services{}, repositories{})
	if err != nil {
		t.Fatalf("newTelegramHandler() error = %v", err)
	}
	if handler != nil {
		t.Fatal("newTelegramHandler() returned handler, want nil")
	}
}

