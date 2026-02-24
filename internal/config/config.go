package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the application.
// We'll add DB, JWT, etc. as the project grows.
type Config struct {
	Port    int
	Env     string
	Version string
	AppName string
	ReadTimeout time.Duration
	WriteTimeout time.Duration
	IdleTimeout time.Duration
}

// Load reads config from environment variables with sensible defaults.
// This is the idiomatic Go pattern — no magic, explicit defaults.
func Load() (*Config, error) {
	port, err := strconv.Atoi(getEnv("PORT", "808"))
	if err != nil {
		return nil, fmt.Errorf("invalid port: %w", err)
	}

	return &Config{
		Port:    port,
		Env:     getEnv("ENV", "development"),
		Version: getEnv("VERSION", "1.0.0"),
		AppName: getEnv("APP_NAME", "TaskMaster"),
		ReadTimeout: getEnvDuration("READ_TIMEOUT", 10*time.Second),
		WriteTimeout: getEnvDuration("WRITE_TIMEOUT", 30*time.Second),
		IdleTimeout: getEnvDuration("IDLE_TIMEOUT", 60*time.Second),
	}, nil
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if envValue := getEnv(key, ""); envValue != "" {
		duration, err := time.ParseDuration(envValue)
		if err != nil {
			fmt.Printf("Invalid duration for %s: %v. Using default %s.\n", key, err, defaultValue)
			return defaultValue
		}
		return duration
	}
	return defaultValue
}

// Private function — lowercase first letter means unexported in Go.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// We are using value reciever here cause we are just reading the config, not modifying it. This is a common pattern for config structs.
func (c Config) IsDevelopment() bool {
	return c.Env == "development"
}

// We are using value reciever here cause we are just reading the config, not modifying it. This is a common pattern for config structs.
func (c Config) Addr() string {
	return fmt.Sprintf(":%d", c.Port)
}