package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSaveConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	// Crear directorio .ghostcli
	os.MkdirAll(filepath.Join(dir, ".ghostcli"), 0700)

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.ProxyPort = 9090
	cfg.Save()

	cfg2, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg2.ProxyPort != 9090 {
		t.Error("config not saved/loaded correctly")
	}
}
