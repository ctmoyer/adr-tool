package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/chrismoyer/adr-tool/internal/config"
)

func TestLoadDefaults(t *testing.T) {
	// Work in a temp dir with no .adr.toml
	tmp := t.TempDir()
	orig, _ := os.Getwd()
	defer os.Chdir(orig)
	os.Chdir(tmp)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Dir != config.DefaultDir {
		t.Errorf("expected Dir=%q, got %q", config.DefaultDir, cfg.Dir)
	}
	if cfg.GraphFile != config.DefaultGraphFile {
		t.Errorf("expected GraphFile=%q, got %q", config.DefaultGraphFile, cfg.GraphFile)
	}
}

func TestSaveAndLoad(t *testing.T) {
	tmp := t.TempDir()
	orig, _ := os.Getwd()
	defer os.Chdir(orig)
	os.Chdir(tmp)

	cfg := &config.Config{
		Dir:       "custom/decisions",
		GraphFile: "custom/decisions/adr-graph.json",
	}
	if err := config.Save(cfg); err != nil {
		t.Fatalf("Save error: %v", err)
	}

	// Verify file was written
	if _, err := os.Stat(filepath.Join(tmp, config.ConfigFilename)); err != nil {
		t.Fatalf("config file not found: %v", err)
	}

	loaded, err := config.Load()
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if loaded.Dir != cfg.Dir {
		t.Errorf("Dir: want %q, got %q", cfg.Dir, loaded.Dir)
	}
	if loaded.GraphFile != cfg.GraphFile {
		t.Errorf("GraphFile: want %q, got %q", cfg.GraphFile, loaded.GraphFile)
	}
}
