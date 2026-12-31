// internal/config/config.go
// Load and validate application settings.

package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Set by task build:dev. Production builds leave this empty.
var developmentDir string

const Filename = "ots.json"

type Settings struct {
	DatabasePath string `json:"database_path"`
	Port         int    `json:"port"`
}

func defaults() Settings {
	return Settings{Port: 24750, DatabasePath: "./otel-store.duckdb"}
}

func Dir() (string, error) {
	if developmentDir != "" {
		return developmentDir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home directory: %w", err)
	}
	return filepath.Join(home, ".config", "dashboard"), nil
}

// Runtime uses defaults only when the settings file is missing.
func Runtime() (Settings, error) {
	dir, err := Dir()
	if err != nil {
		return Settings{}, err
	}
	cfg, err := Load(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return defaults(), nil
	}
	return cfg, err
}

func Load(dir string) (Settings, error) {
	path := filepath.Join(dir, Filename)
	data, err := os.ReadFile(path)
	if err != nil {
		return Settings{}, fmt.Errorf("read settings: %w", err)
	}
	cfg := defaults()
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return Settings{}, fmt.Errorf("%s: %w", path, err)
	}
	if !json.Valid(data) || bytes.TrimSpace(data)[0] != '{' {
		return Settings{}, fmt.Errorf("%s: expected one JSON object", path)
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return Settings{}, fmt.Errorf("%s: port must be between 1 and 65535", path)
	}
	if strings.TrimSpace(cfg.DatabasePath) == "" {
		return Settings{}, fmt.Errorf("%s: database_path must not be empty", path)
	}
	return cfg, nil
}

// Init reports whether it created the file. Never replace existing settings.
func Init(dir string) (bool, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return false, fmt.Errorf("create config directory: %w", err)
	}
	path := filepath.Join(dir, Filename)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) {
		_, err = Load(dir)
		return false, err
	}
	if err != nil {
		return false, err
	}
	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(defaults())
	if err = errors.Join(err, f.Close()); err != nil {
		return false, errors.Join(err, os.Remove(path))
	}
	return true, nil
}
