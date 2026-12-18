package config_test

import (
	"testing"
	"time"

	"github.com/flashlabs/kiss-samples/t-setenv"
)

func TestLoadConfig(t *testing.T) {
	t.Run("reads request timeout", func(t *testing.T) {
		t.Setenv("REQUEST_TIMEOUT", "250ms")

		cfg, err := config.LoadConfig()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.RequestTimeout != 250*time.Millisecond {
			t.Fatalf("request timeout = %v, want 250ms", cfg.RequestTimeout)
		}
	})
}

func TestConfigRejectsNegativeRequestTimeout(t *testing.T) {
	t.Parallel()

	cfg := config.Config{RequestTimeout: -time.Second}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected an error for a negative request timeout")
	}
}
