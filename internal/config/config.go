package config

import (
	"errors"
	"fmt"
	"os"
)

// Config holds the application configuration.
type Config struct {
	BaseURL   string
	APIKey    string
	Transport string // stdio or http
	Port      string // for http transport
	Host      string // for http transport
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		BaseURL:   os.Getenv("DAWARICH_BASE_URL"),
		APIKey:    os.Getenv("DAWARICH_API_KEY"),
		Transport: os.Getenv("DAWARICH_MCP_TRANSPORT"),
		Port:      os.Getenv("DAWARICH_MCP_PORT"),
		Host:      os.Getenv("DAWARICH_MCP_HOST"),
	}

	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://dawarich.theblueonion.app/api/v1/"
	}
	if cfg.APIKey == "" {
		return nil, errors.New("DAWARICH_API_KEY is required")
	}

	if cfg.Transport == "" {
		cfg.Transport = "stdio" // Default
	}

	if cfg.Transport == "http" {
		if cfg.Port == "" {
			cfg.Port = "8080" // Default port for HTTP
		}
		if cfg.Host == "" {
			cfg.Host = "127.0.0.1" // Default host for HTTP
		}
	}

	return cfg, nil
}

// Validate checks if the configuration is sound.
func (c *Config) Validate() error {
	if c.Transport != "stdio" && c.Transport != "http" {
		return fmt.Errorf("invalid transport: %s, must be stdio or http", c.Transport)
	}
	return nil
}
