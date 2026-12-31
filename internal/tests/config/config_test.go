package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"otel-store/internal/config"
)

func TestInit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".otel")
	path := filepath.Join(dir, "ots.json")
	created, err := config.Init(dir)
	if err != nil || !created {
		t.Fatalf("init: %v, %v", created, err)
	}
	cfg, err := config.Load(dir)
	if err != nil || cfg.Port != 24750 || cfg.DatabasePath != "./otel-store.duckdb" {
		t.Fatalf("defaults: %+v, %v", cfg, err)
	}
	const custom = `{"port":1234}`
	if err := os.WriteFile(path, []byte(custom), 0o600); err != nil {
		t.Fatal(err)
	}
	created, err = config.Init(dir)
	if err != nil || created {
		t.Fatalf("repeat: %v, %v", created, err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != custom {
		t.Fatalf("existing file: %s, %v", data, err)
	}
	cfg, err = config.Load(dir)
	if err != nil || cfg.Port != 1234 || cfg.DatabasePath != "./otel-store.duckdb" {
		t.Fatalf("overlay: %+v, %v", cfg, err)
	}
}

func TestRejectInvalidConfig(t *testing.T) {
	dir := t.TempDir()
	for _, data := range []string{`{`, `null`, `{} {}`, `{"host":"any"}`, `{"port":0}`, `{"port":65536}`, `{"database_path":" "}`} {
		if err := os.WriteFile(filepath.Join(dir, "ots.json"), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := config.Init(dir); err == nil {
			t.Errorf("accepted %s", data)
		}
	}
}

func TestRuntime(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg, err := config.Runtime()
	if err != nil || cfg.Port != 24750 || cfg.DatabasePath != "./otel-store.duckdb" {
		t.Fatal(cfg, err)
	}
	dir, err := config.Dir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, config.Filename)
	if err := os.WriteFile(path, []byte(`{"port":1234,"database_path":"my.db"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err = config.Runtime()
	if err != nil || cfg.Port != 1234 || cfg.DatabasePath != "my.db" {
		t.Fatal(cfg, err)
	}
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Runtime(); err == nil {
		t.Fatal("invalid config ignored")
	}
}
