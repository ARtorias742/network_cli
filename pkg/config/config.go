// Package config loads network-cli configuration.
package config

// LogConfig controls logger output.
type LogConfig struct {
	Level  string
	Format string
}

// Config is the top-level network-cli configuration.
type Config struct {
	Log LogConfig
}

// Load returns the effective configuration. Environment overrides are optional.
func Load() (*Config, error) {
	level := "info"
	format := "console"
	return &Config{Log: LogConfig{Level: level, Format: format}}, nil
}
