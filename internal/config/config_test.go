package config

import (
	"strings"
	"testing"
)

const validSecret = "test-secret-that-is-at-least-32-characters-long"

func setValidEnv(t *testing.T) {
	t.Helper()
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/bookstore?sslmode=disable")
	t.Setenv("JWT_SECRET", validSecret)
	t.Setenv("LOG_LEVEL", "")
}

func TestLoadDefaults(t *testing.T) {
	setValidEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want default 8080", cfg.Port)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel = %q, want default info", cfg.LogLevel)
	}
}

func TestLoadReadsValues(t *testing.T) {
	setValidEnv(t)
	t.Setenv("PORT", "9090")
	t.Setenv("LOG_LEVEL", "debug")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := Config{
		Port:        "9090",
		DatabaseURL: "postgres://user:pass@localhost:5432/bookstore?sslmode=disable",
		JWTSecret:   validSecret,
		LogLevel:    "debug",
	}
	if cfg != want {
		t.Errorf("Load() = %+v, want %+v", cfg, want)
	}
}

func TestLoadInvalid(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		value   string
		wantErr string
	}{
		{"missing DATABASE_URL", "DATABASE_URL", "", "DATABASE_URL is required"},
		{"missing JWT_SECRET", "JWT_SECRET", "", "JWT_SECRET is required"},
		{"weak JWT_SECRET", "JWT_SECRET", "short", "JWT_SECRET is too weak"},
		{"non-numeric PORT", "PORT", "abc", "PORT must be a number"},
		{"PORT out of range", "PORT", "70000", "PORT must be a number"},
		{"unknown LOG_LEVEL", "LOG_LEVEL", "verbose", "LOG_LEVEL must be"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv(tt.key, tt.value)

			_, err := Load()
			if err == nil {
				t.Fatalf("Load() error = nil, want %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Load() error = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoadReportsAllProblems(t *testing.T) {
	setValidEnv(t)
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil, want errors")
	}
	for _, want := range []string{"DATABASE_URL is required", "JWT_SECRET is required"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Load() error = %q, want it to contain %q", err, want)
		}
	}
}
