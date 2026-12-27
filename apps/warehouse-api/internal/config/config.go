// Package config loads warehouse-api configuration on top of platform/config.
package config

import platformconfig "github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"

// Config holds system-specific configuration for warehouse-api.
type Config struct {
	platformconfig.Config
}

// Load reads environment variables, applies defaults, and validates configuration.
func Load() (Config, error) {
	base, err := platformconfig.Load()
	if err != nil {
		return Config{}, err
	}
	return Config{Config: base}, nil
}
