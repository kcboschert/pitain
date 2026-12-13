package config_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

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
	if cfg.LlamacppPresetsFile != "" {
		t.Fatalf("presets file = %q, want empty", cfg.LlamacppPresetsFile)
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

func TestPresetsFile(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "llamacpp_presets_file: /home/testuser/presets.ini"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.LlamacppPresetsFile != "/home/testuser/presets.ini" {
		t.Fatalf("presets file = %q, want /home/testuser/presets.ini", cfg.LlamacppPresetsFile)
	}
}

func TestPresetsFileUnset(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "provider: llamacpp"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.LlamacppPresetsFile != "" {
		t.Fatalf("presets file = %q, want empty", cfg.LlamacppPresetsFile)
	}
}

func TestPresetsFileNull(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "llamacpp_presets_file: null"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.LlamacppPresetsFile != "" {
		t.Fatalf("presets file = %q, want empty", cfg.LlamacppPresetsFile)
	}
}

func TestContainerBackendDefaults(t *testing.T) {
	// missing file
	cfg, err := config.Load(filepath.Join(t.TempDir(), "pitain.yaml"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ContainerBackend != "podman" {
		t.Fatalf("ContainerBackend = %q, want podman", cfg.ContainerBackend)
	}
	// file with other keys but no container_backend
	cfg, err = config.Load(writeFile(t, "provider: ollama"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ContainerBackend != "podman" {
		t.Fatalf("ContainerBackend = %q, want podman", cfg.ContainerBackend)
	}
}

func TestContainerBackendDocker(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "container_backend: docker"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ContainerBackend != "docker" {
		t.Fatalf("ContainerBackend = %q, want docker", cfg.ContainerBackend)
	}
}

func TestContainerBackendNull(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "container_backend: null"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ContainerBackend != "podman" {
		t.Fatalf("ContainerBackend = %q, want podman", cfg.ContainerBackend)
	}
}

// The environment key is absent: no override should be written.
func TestEnvironmentAbsent(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "provider: ollama"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.HasEnvironment() {
		t.Fatal("HasEnvironment() = true, want false")
	}
}

func TestEnvironmentNull(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "environment: null"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.HasEnvironment() {
		t.Fatal("HasEnvironment() = true, want false for explicit null")
	}
}

// The list form passes through byte-for-byte: compose interpolates
// ${...} itself, so the raw YAML must survive untouched.
func TestEnvironmentListPassesThrough(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "environment:\n  - DEBUG\n  - API_KEY=${API_KEY}"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.HasEnvironment() {
		t.Fatal("HasEnvironment() = false, want true")
	}
	out, err := yaml.Marshal(cfg.Environment)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	want := "- DEBUG\n- API_KEY=${API_KEY}\n"
	if string(out) != want {
		t.Fatalf("environment YAML = %q, want %q", out, want)
	}
}

// The map form works identically, like docker's environment attribute.
func TestEnvironmentMapPassesThrough(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "environment:\n  DEBUG: \"true\"\n  API_KEY: secret"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.HasEnvironment() {
		t.Fatal("HasEnvironment() = false, want true")
	}
	out, err := yaml.Marshal(cfg.Environment)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	want := "DEBUG: \"true\"\nAPI_KEY: secret\n"
	if string(out) != want {
		t.Fatalf("environment YAML = %q, want %q", out, want)
	}
}

func TestInvalidContainerBackend(t *testing.T) {
	path := writeFile(t, "container_backend: podmanx")
	_, err := config.Load(path)
	if err == nil {
		t.Fatal("expected error for invalid container_backend")
	}
	msg := err.Error()
	if !strings.Contains(msg, "Invalid container_backend 'podmanx'") || !strings.Contains(msg, path) {
		t.Fatalf("error = %q", msg)
	}
	// Case-sensitive like provider: "Docker" is rejected, not defaulted.
	if _, err := config.Load(writeFile(t, "container_backend: Docker")); err == nil {
		t.Fatal("expected error for 'Docker'")
	}
}

func TestPiVolumes(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "pi_volumes:\n  - ~/.gitconfig:/root/.gitconfig:ro\n  - ~/data:/root/data:ro"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"~/.gitconfig:/root/.gitconfig:ro", "~/data:/root/data:ro"}
	if !reflect.DeepEqual(cfg.PiVolumes, want) {
		t.Fatalf("PiVolumes = %q, want %q", cfg.PiVolumes, want)
	}
}

func TestProviderVolumes(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "provider_volumes:\n  - /data/models:/models:ro"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"/data/models:/models:ro"}
	if !reflect.DeepEqual(cfg.ProviderVolumes, want) {
		t.Fatalf("ProviderVolumes = %q, want %q", cfg.ProviderVolumes, want)
	}
}

func TestVolumesAbsent(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "provider: ollama"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.PiVolumes != nil || cfg.ProviderVolumes != nil {
		t.Fatalf("volumes = %q/%q, want nil", cfg.PiVolumes, cfg.ProviderVolumes)
	}
}

func TestVolumesNull(t *testing.T) {
	cfg, err := config.Load(writeFile(t, "pi_volumes: null\nprovider_volumes: null"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.PiVolumes != nil || cfg.ProviderVolumes != nil {
		t.Fatalf("volumes = %q/%q, want nil for explicit null", cfg.PiVolumes, cfg.ProviderVolumes)
	}
}
