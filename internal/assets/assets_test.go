package assets_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/kcboschert/pitain/internal/assets"
)

const stampFile = "assets.sha256"

// setupCache points the cache at a fresh temp dir and clears PITAIN_DIR.
func setupCache(t *testing.T) string {
	t.Setenv("PITAIN_DIR", "")
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	return cache
}

func TestEnsureExtractsFiles(t *testing.T) {
	cache := setupCache(t)
	dir, err := assets.Ensure()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := filepath.Join(cache, "pitain"); dir != want {
		t.Fatalf("dir = %q, want %q", dir, want)
	}
	for _, name := range []string{
		"compose.deps.yaml",
		"compose.agent.yaml",
		"Dockerfile",
		"image/mise_config.toml",
		"image/entrypoint.sh",
		"image/forward-8080.sh",
	} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("%s missing: %v", name, err)
		}
	}
}

// When the stamp matches, Ensure must not touch the files — that is what
// keeps fresh runs write-free.
func TestEnsureSkipsWhenStampMatches(t *testing.T) {
	setupCache(t)
	dir, err := assets.Ensure()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	target := filepath.Join(dir, "compose.deps.yaml")
	if err := os.WriteFile(target, []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := assets.Ensure(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "tampered" {
		t.Fatalf("file was rewritten on the skip path: %q", got)
	}
}

// A missing stamp (fresh binary, cleaned cache, killed extract) must
// trigger re-extraction that restores the files.
func TestEnsureReextractsWhenStampMissing(t *testing.T) {
	setupCache(t)
	dir, err := assets.Ensure()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	target := filepath.Join(dir, "compose.deps.yaml")
	original, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, stampFile)); err != nil {
		t.Fatal(err)
	}
	if _, err := assets.Ensure(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(original) {
		t.Fatal("file was not restored after stamp removal")
	}
}

func TestEnsurePitainDirOverride(t *testing.T) {
	custom := t.TempDir()
	t.Setenv("PITAIN_DIR", custom)
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	dir, err := assets.Ensure()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dir != custom {
		t.Fatalf("dir = %q, want %q", dir, custom)
	}
	if _, err := os.Stat(filepath.Join(cache, "pitain")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cache dir should not be created: %v", err)
	}
}

func TestEnsureFailsWithoutHome(t *testing.T) {
	t.Setenv("PITAIN_DIR", "")
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", "")
	if _, err := assets.Ensure(); err == nil {
		t.Fatal("expected error when no cache dir can be resolved")
	}
}
