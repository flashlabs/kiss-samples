package config

import (
	"errors"
	"fmt"
	"os"
	"time"
)

type Config struct {
	RequestTimeout time.Duration
}

func LoadConfig() (Config, error) {
	requestTimeout, err := time.ParseDuration(os.Getenv("REQUEST_TIMEOUT"))
	if err != nil {
		return Config{}, fmt.Errorf("REQUEST_TIMEOUT: %w", err)
	}

	cfg := Config{RequestTimeout: requestTimeout}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.RequestTimeout <= 0 {
		return errors.New("request timeout must be positive")
	}
	return nil
}
