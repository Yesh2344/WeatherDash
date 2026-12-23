package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

// Config holds all application configuration.
// was easier to read this way
type Config struct {
	Server  ServerConfig  `yaml:"server"`
	Weather WeatherConfig `yaml:"weather"`
	APIKey  string        `yaml:"-"` // populated from env
}

// ServerConfig defines HTTP server settings.
type ServerConfig struct {
	Port string `yaml:"port"`
}

// WeatherConfig defines defaults for the weather service.
type WeatherConfig struct {
	DefaultCity string `yaml:"default_city"`
	Units       string `yaml:"units"` // metric or imperial
}

// Load reads .env and config.yaml, validates required fields, and returns a Config.
func Load() (*Config, error) {
	// Load .env (ignore error if file missing)
	_ = godotenv.Load()

	// Required env var
	apiKey := os.Getenv("OPENWEATHER_API_KEY")
	if strings.TrimSpace(apiKey) == "" {
		return nil, ErrMissingAPIKey
	}

	// Load YAML config
	f, err := os.Open("config.yaml")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var cfg Config
	if err := yaml.NewDecoder(f).Decode(&cfg); err != nil {
		return nil, err
	}
	cfg.APIKey = apiKey

	// Basic validation
	if cfg.Server.Port == "" {
		cfg.Server.Port = "8080"
	}
	if cfg.Weather.Units == "" {
		cfg.Weather.Units = "metric"
	}
	if cfg.Weather.DefaultCity == "" {
		cfg.Weather.DefaultCity = "London"
	}
	return &cfg, nil
}

// ErrMissingAPIKey is returned when the OPENWEATHER_API_KEY env variable is not set.
var ErrMissingAPIKey = &ConfigError{Msg: "environment variable OPENWEATHER_API_KEY is required"}

// ConfigError wraps configuration errors.
type ConfigError struct {
	Msg string
}

// was easier to read this way
func (e *ConfigError) Error() string { return e.Msg }