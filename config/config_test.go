package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadServer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.yml")
	writeConfig(t, path, `
control_addr: 127.0.0.1:7000
public_addr: 127.0.0.1:8000
data_addr: 127.0.0.1:9000
token: secret
`)

	cfg, err := LoadServer(path)
	if err != nil {
		t.Fatalf("LoadServer returned error: %v", err)
	}
	if cfg.PublicAddr != "127.0.0.1:8000" {
		t.Fatalf("unexpected public addr: %s", cfg.PublicAddr)
	}
}

func TestLoadClient(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client.yml")
	writeConfig(t, path, `
name: demo
control_addr: 127.0.0.1:7000
data_addr: 127.0.0.1:9000
target_addr: 127.0.0.1:8080
`)

	cfg, err := LoadClient(path)
	if err != nil {
		t.Fatalf("LoadClient returned error: %v", err)
	}
	if cfg.Name != "demo" {
		t.Fatalf("unexpected name: %s", cfg.Name)
	}
}

func writeConfig(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write config failed: %v", err)
	}
}
