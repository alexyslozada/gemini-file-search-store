package config

import (
	"log/slog"
	"os"
	"testing"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid configuration",
			cfg: &Config{
				APIKey:     "test-api-key",
				FolderPath: "/test/path",
				StoreName:  "test-store",
				LogLevel:   "info",
			},
			wantErr: false,
		},
		{
			name: "missing API key",
			cfg: &Config{
				FolderPath: "/test/path",
				StoreName:  "test-store",
				LogLevel:   "info",
			},
			wantErr: true,
			errMsg:  "API Key requerida",
		},
		{
			name: "missing folder path when not skipping upload",
			cfg: &Config{
				APIKey:     "test-api-key",
				StoreName:  "test-store",
				LogLevel:   "info",
				SkipUpload: false,
			},
			wantErr: true,
			errMsg:  "se requiere -folder",
		},
		{
			name: "valid when skipping upload without folder",
			cfg: &Config{
				APIKey:     "test-api-key",
				StoreName:  "test-store",
				LogLevel:   "info",
				SkipUpload: true,
			},
			wantErr: false,
		},
		{
			name: "invalid log level",
			cfg: &Config{
				APIKey:     "test-api-key",
				FolderPath: "/test/path",
				StoreName:  "test-store",
				LogLevel:   "invalid",
			},
			wantErr: true,
			errMsg:  "nivel de log inválido",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil && tt.errMsg != "" {
				if !containsString(err.Error(), tt.errMsg) {
					t.Errorf("Config.Validate() error = %v, want error containing %v", err, tt.errMsg)
				}
			}
		})
	}
}

func TestConfig_GetLogLevel(t *testing.T) {
	tests := []struct {
		name     string
		logLevel string
		want     slog.Level
	}{
		{
			name:     "debug level",
			logLevel: "debug",
			want:     slog.LevelDebug,
		},
		{
			name:     "info level",
			logLevel: "info",
			want:     slog.LevelInfo,
		},
		{
			name:     "warn level",
			logLevel: "warn",
			want:     slog.LevelWarn,
		},
		{
			name:     "error level",
			logLevel: "error",
			want:     slog.LevelError,
		},
		{
			name:     "invalid defaults to info",
			logLevel: "invalid",
			want:     slog.LevelInfo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{LogLevel: tt.logLevel}
			if got := cfg.GetLogLevel(); got != tt.want {
				t.Errorf("Config.GetLogLevel() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLoad_EnvVarAPIKey(t *testing.T) {
	// Save original args and restore after test
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	// Set environment variable
	os.Setenv("GEMINI_API_KEY", "env-api-key")
	defer os.Unsetenv("GEMINI_API_KEY")

	// Mock command line args (skip upload to avoid folder requirement)
	os.Args = []string{"cmd", "-skip-upload"}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.APIKey != "env-api-key" {
		t.Errorf("Load() APIKey = %v, want %v", cfg.APIKey, "env-api-key")
	}
}

// Helper function
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && stringContains(s, substr))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
