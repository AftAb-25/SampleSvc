package data

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/privateerproj/privateer-sdk/config"
)

func TestLoader(t *testing.T) {
	t.Run("missing repo_path returns error", func(t *testing.T) {
		cfg := &config.Config{Vars: map[string]any{}}
		if _, err := Loader(cfg); err == nil {
			t.Fatal("expected error when repo_path is empty")
		}
	})

	t.Run("nonexistent directory returns error", func(t *testing.T) {
		cfg := &config.Config{Vars: map[string]any{"repo_path": filepath.Join(t.TempDir(), "missing")}}
		if _, err := Loader(cfg); err == nil {
			t.Fatal("expected error for missing directory")
		}
	})

	t.Run("loads SECURITY.md from repo root", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "SECURITY.md"), []byte("Contact security@example.com"), 0644); err != nil {
			t.Fatal(err)
		}
		cfg := &config.Config{Vars: map[string]any{"repo_path": dir}}
		raw, err := Loader(cfg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		p := raw.(Payload)
		if !p.HasSecurityDoc || p.SecurityDocPath != "SECURITY.md" {
			t.Fatalf("expected SECURITY.md to be loaded, got %+v", p)
		}
	})
}
