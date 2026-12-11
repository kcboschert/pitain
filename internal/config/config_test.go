package config_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kcboschert/pitain/internal/config"
)

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pitain.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestMissingFile(t *testing.T) {
	cfg, err := config.Load(filepath.Join(t.TempDir(), "pitain.yaml"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Provider != "llamacpp" {
		t.Fatalf("provider = %q, want llamacpp", cfg.Provider)
	}
	if len(cfg.LlamacppArgs) != 0 {
		t.Fatalf("args = %v, want none", cfg.LlamacppArgs)
	}
}

func TestProviderOllama(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "provider: ollama"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Provider != "ollama" {
		t.Fatalf("provider = %q, want ollama", cfg.Provider)
	}
}

func TestProviderNull(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "provider: null"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Provider != "llamacpp" {
		t.Fatalf("provider = %q, want llamacpp", cfg.Provider)
	}
}

// A quoted "null" is a literal string, not a YAML null. It is not a valid
// provider and must be rejected, not silently defaulted (the bash yq
// pipeline printed the string "null", which the old code special-cased).
func TestProviderQuotedNullRejected(t *testing.T) {
	_, err := config.Load(writeFile(t, `provider: "null"`))
	if err == nil {
		t.Fatal("expected error for quoted 'null' provider")
	}
}

func TestInvalidProvider(t *testing.T) {
	path := writeFile(t, "provider: docker")
	_, err := config.Load(path)
	if err == nil {
		t.Fatal("expected error for invalid provider")
	}
	msg := err.Error()
	if !strings.Contains(msg, "Invalid provider 'docker'") || !strings.Contains(msg, path) {
		t.Fatalf("error = %q", msg)
	}
}

func TestMalformedYAML(t *testing.T) {
	_, err := config.Load(writeFile(t, "provider: [unclosed"))
	if err == nil {
		t.Fatal("expected parse error for malformed YAML")
	}
}

func TestArgsString(t *testing.T) {
	cfg, err := config.Load(writeFile(t, `llamacpp_args: "--hf x --port 8081"`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"--hf", "x", "--port", "8081"}
	if !reflect.DeepEqual(cfg.LlamacppArgs, want) {
		t.Fatalf("args = %v, want %v", cfg.LlamacppArgs, want)
	}
}

func TestArgsList(t *testing.T) {
	cfg, err := config.Load(writeFile(t, `llamacpp_args: ["-m", "/models/x.gguf"]`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"-m", "/models/x.gguf"}
	if !reflect.DeepEqual(cfg.LlamacppArgs, want) {
		t.Fatalf("args = %v, want %v", cfg.LlamacppArgs, want)
	}
}