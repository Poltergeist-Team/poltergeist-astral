package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Helper()

	// Save original env
	origEnv := os.Environ()
	os.Clearenv()

	// Set specific values
	_ = os.Setenv("ASTRAL_ADDR", ":9000")
	_ = os.Setenv("ASTRAL_MAX_OPS", "500")
	_ = os.Setenv("ASTRAL_ALLOW_MAINNET", "true")
	_ = os.Setenv("ASTRAL_CORS_ORIGINS", "http://localhost:3000,http://example.com")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	tests := []struct {
		name     string
		field    any
		expected any
	}{
		{"Addr", cfg.Addr, ":9000"},
		{"MaxOps", cfg.MaxOps, 500},
		{"AllowMainnet", cfg.AllowMainnet, true},
		{"HTTPTimeout", cfg.HTTPTimeout, 10 * time.Second},
		{"CacheTTL", cfg.CacheTTL, 60 * time.Second},
		{"RateLimitRPS", cfg.RateLimitRPS, 2},
	}

	for _, tt := range tests {
		if tt.field != tt.expected {
			t.Errorf("%s: got %v, want %v", tt.name, tt.field, tt.expected)
		}
	}

	if len(cfg.CORSOrigins) != 2 {
		t.Errorf("CORSOrigins: got %d origins, want 2", len(cfg.CORSOrigins))
	}

	// Restore env
	os.Clearenv()
	for _, env := range origEnv {
		if i := len(env); i > 0 {
			parts := strings.SplitN(env, "=", 2)
			if len(parts) == 2 {
				_ = os.Setenv(parts[0], parts[1])
			}
		}
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
	}{
		{
			name: "valid config",
			cfg: &Config{
				Addr:         ":8080",
				MaxOps:       1000,
				HTTPTimeout:  10 * time.Second,
				CacheTTL:     60 * time.Second,
				RateLimitRPS: 2,
				CORSOrigins:  []string{"http://localhost:5173"},
			},
			wantErr: false,
		},
		{
			name: "invalid MaxOps: too low",
			cfg: &Config{
				MaxOps:       0,
				HTTPTimeout:  10 * time.Second,
				CacheTTL:     60 * time.Second,
				RateLimitRPS: 2,
				CORSOrigins:  []string{"http://localhost:5173"},
			},
			wantErr: true,
		},
		{
			name: "invalid MaxOps: too high",
			cfg: &Config{
				MaxOps:       1001,
				HTTPTimeout:  10 * time.Second,
				CacheTTL:     60 * time.Second,
				RateLimitRPS: 2,
				CORSOrigins:  []string{"http://localhost:5173"},
			},
			wantErr: true,
		},
		{
			name: "empty CORSOrigins",
			cfg: &Config{
				MaxOps:       100,
				HTTPTimeout:  10 * time.Second,
				CacheTTL:     60 * time.Second,
				RateLimitRPS: 2,
				CORSOrigins:  []string{},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
