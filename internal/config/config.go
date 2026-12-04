package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	Addr               string
	HorizonTestnetURL  string
	HorizonMainnetURL  string
	AllowMainnet       bool
	CORSOrigins        []string
	MaxOps             int
	HTTPTimeout        time.Duration
	CacheTTL           time.Duration
	RateLimitRPS       int
}

// Load reads configuration from environment variables and returns a validated Config.
// Returns an error if any value is invalid.
func Load() (*Config, error) {
	cfg := &Config{
		Addr:              getEnv("ASTRAL_ADDR", ":8080"),
		HorizonTestnetURL: getEnv("ASTRAL_HORIZON_TESTNET_URL", "https://horizon-testnet.stellar.org"),
		HorizonMainnetURL: getEnv("ASTRAL_HORIZON_MAINNET_URL", "https://horizon.stellar.org"),
		AllowMainnet:      getBoolEnv("ASTRAL_ALLOW_MAINNET", false),
		CORSOrigins:       getEnvList("ASTRAL_CORS_ORIGINS", "http://localhost:5173"),
		MaxOps:            getIntEnv("ASTRAL_MAX_OPS", 1000),
		HTTPTimeout:       getDurationEnv("ASTRAL_HTTP_TIMEOUT", 10*time.Second),
		CacheTTL:          getDurationEnv("ASTRAL_CACHE_TTL", 60*time.Second),
		RateLimitRPS:      getIntEnv("ASTRAL_RATE_LIMIT_RPS", 2),
	}

	// Validate
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if c.MaxOps < 1 || c.MaxOps > 1000 {
		return fmt.Errorf("ASTRAL_MAX_OPS must be between 1 and 1000, got %d", c.MaxOps)
	}
	if c.HTTPTimeout < time.Second || c.HTTPTimeout > 5*time.Minute {
		return fmt.Errorf("ASTRAL_HTTP_TIMEOUT must be between 1s and 5m, got %v", c.HTTPTimeout)
	}
	if c.CacheTTL < time.Second || c.CacheTTL > 24*time.Hour {
		return fmt.Errorf("ASTRAL_CACHE_TTL must be between 1s and 24h, got %v", c.CacheTTL)
	}
	if c.RateLimitRPS < 1 || c.RateLimitRPS > 100 {
		return fmt.Errorf("ASTRAL_RATE_LIMIT_RPS must be between 1 and 100, got %d", c.RateLimitRPS)
	}
	if len(c.CORSOrigins) == 0 {
		return fmt.Errorf("ASTRAL_CORS_ORIGINS must not be empty")
	}
	return nil
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvList(key, defaultVal string) []string {
	val := getEnv(key, defaultVal)
	parts := strings.Split(val, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func getBoolEnv(key string, defaultVal bool) bool {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	b, err := strconv.ParseBool(val)
	if err != nil {
		return defaultVal
	}
	return b
}

func getIntEnv(key string, defaultVal int) int {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	i, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}
	return i
}

func getDurationEnv(key string, defaultVal time.Duration) time.Duration {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	d, err := time.ParseDuration(val)
	if err != nil {
		return defaultVal
	}
	return d
}
