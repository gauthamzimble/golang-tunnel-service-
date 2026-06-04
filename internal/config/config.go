package config

import (
	"os"
	"time"
)

// Config holds all configuration properties for the application
type Config struct {
	ServerPort    string
	BackendWSURL  string
	PinPadPort    string
	PinPadBaud    int
	PinPadTimeout time.Duration
}

// LoadConfig creates the initial configuration by pulling from environment variables
// or falling back to safe local defaults.
func LoadConfig() Config {
	return Config{
		ServerPort:    getEnv("SERVER_PORT", ":3000"),
		BackendWSURL:  getEnv("BACKEND_WS_URL", "ws://localhost:4000/ws/connect?identity=device-002"),
		PinPadPort:    getEnv("PINPAD_PORT", "COM8"),
		PinPadBaud:    115200, // Hardcoded for this specific simulator hardware
		PinPadTimeout: 5 * time.Second,
	}
}

// getEnv is a utility to fetch environment variables with a fallback default
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
