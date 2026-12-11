package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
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

func TestResolvePitainDirEnv(t *testing.T) {
	t.Setenv("PITAIN_DIR", "/custom/repo")
	got, err := app.ResolvePitainDir("/exe/dir")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "/custom/repo" {
		t.Fatalf("got %q, want /custom/repo", got)
	}
}

func TestResolvePitainDirExeDir(t *testing.T) {
	t.Setenv("PITAIN_DIR", "")
	exeDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(exeDir, "compose.deps.yaml"), []byte("services: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := app.ResolvePitainDir(exeDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != exeDir {
		t.Fatalf("got %q, want %q", got, exeDir)
	}
}

func TestResolvePitainDirNotFound(t *testing.T) {
	t.Setenv("PITAIN_DIR", "")
	_, err := app.ResolvePitainDir(t.TempDir())
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "set PITAIN_DIR") {
		t.Fatalf("err = %q, want mention of PITAIN_DIR", err)
	}
}