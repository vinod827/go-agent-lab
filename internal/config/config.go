// Package config loads settings from environment variables.
package config

import "os"

// Config holds the settings shared by the binaries in this repo.
type Config struct {
	ServerName    string
	ServerVersion string
}

// Load reads the settings from the environment, falling back to defaults.
func Load() Config {
	return Config{
		ServerName:    getEnv("MCP_SERVER_NAME", "go-agent-lab"),
		ServerVersion: getEnv("MCP_SERVER_VERSION", "0.1.0"),
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
