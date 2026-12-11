package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/kcboschert/pitain/internal/app"
)

func TestEnsureOllamaDirCreates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models")
	var out bytes.Buffer
	if err := app.EnsureOllamaDir(path, &out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("directory not created: %v", err)
	}
	if want := "Creating directory: " + path + "\n"; out.String() != want {
		t.Fatalf("out = %q, want %q", out.String(), want)
	}
}

func TestEnsureOllamaDirExists(t *testing.T) {
	path := t.TempDir()
	var out bytes.Buffer
	if err := app.EnsureOllamaDir(path, &out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := "Directory exists: " + path + "\n"; out.String() != want {
		t.Fatalf("out = %q, want %q", out.String(), want)
	}
}
