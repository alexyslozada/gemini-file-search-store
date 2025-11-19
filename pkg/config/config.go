package config

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
)

// Config holds the application configuration
type Config struct {
	APIKey            string
	FolderPath        string
	StoreName         string
	Query             string
	SkipUpload        bool
	ReplaceDuplicates bool
	LogLevel          string
}

// Load loads configuration from flags and environment variables
func Load() (*Config, error) {
	cfg := &Config{}

	// Define flags - IMPORTANT: Don't use os.Getenv() here as it compiles the value into the binary
	flag.StringVar(&cfg.APIKey, "api-key", "", "API Key de Gemini")
	flag.StringVar(&cfg.FolderPath, "folder", "", "Carpeta con archivos Markdown")
	flag.StringVar(&cfg.StoreName, "store-name", "markdown-knowledge-base", "Nombre del File Search Store")
	flag.StringVar(&cfg.Query, "query", "", "Consulta directa (sin modo interactivo)")
	flag.BoolVar(&cfg.SkipUpload, "skip-upload", false, "Saltar carga de archivos y solo consultar")
	flag.BoolVar(&cfg.ReplaceDuplicates, "replace-duplicates", false, "Reemplazar archivos duplicados al subir")
	flag.StringVar(&cfg.LogLevel, "log-level", "info", "Nivel de log (debug, info, warn, error)")
	flag.Parse()

	// Load from environment if not provided via flag
	if cfg.APIKey == "" {
		cfg.APIKey = os.Getenv("GEMINI_API_KEY")
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.APIKey == "" {
		return errors.New("API Key requerida. Usa -api-key o configura GEMINI_API_KEY")
	}

	if !c.SkipUpload && c.FolderPath == "" {
		return errors.New("se requiere -folder con la ruta a la carpeta de archivos Markdown")
	}

	// Validate log level
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
		// valid
	default:
		return fmt.Errorf("nivel de log inválido: %s (usa: debug, info, warn, error)", c.LogLevel)
	}

	return nil
}

// GetLogLevel returns the slog.Level for the configured log level
func (c *Config) GetLogLevel() slog.Level {
	switch c.LogLevel {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
