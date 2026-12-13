package podman_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/kcboschert/pitain/internal/podman"
)

// envNode parses YAML the same way the config loader does and returns the
// raw environment node, so tests exercise the real pass-through shape.
func envNode(t *testing.T, yamlSrc string) yaml.Node {
	t.Helper()
	var raw struct {
		Environment yaml.Node `yaml:"environment"`
	}
	if err := yaml.Unmarshal([]byte(yamlSrc), &raw); err != nil {
		t.Fatalf("parse error: %v", err)
	}
	return raw.Environment
}

func TestComposeArgs(t *testing.T) {
	got := podman.ComposeArgs("llamacpp", "pitain-deps", []string{"a.yaml", "b.yaml"}, []string{"up", "-d"})
	want := []string{"compose", "--profile", "llamacpp", "-p", "pitain-deps", "-f", "a.yaml", "-f", "b.yaml", "up", "-d"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestComposeArgsEmptyProfileOmitsFlag(t *testing.T) {
	got := podman.ComposeArgs("", "proj", []string{"f.yaml"}, []string{"up", "-d"})
	want := []string{"compose", "-p", "proj", "-f", "f.yaml", "up", "-d"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestWritePresetOverride(t *testing.T) {
	path, err := podman.WritePresetOverride("/home/testuser/presets.ini")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer os.Remove(path)
	want := "services:\n  llamacpp:\n    command:\n" +
		"      - '--models-preset'\n" +
		"      - '/root/pitain-presets.ini'\n" +
		"    volumes:\n" +
		"      - '/home/testuser/presets.ini:/root/pitain-presets.ini:ro'\n"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != want {
		t.Fatalf("override content = %q, want %q", string(data), want)
	}
}

func TestWritePresetOverrideEscapesQuote(t *testing.T) {
	path, err := podman.WritePresetOverride("/home/testuser/it's.ini")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer os.Remove(path)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(data), `'/home/testuser/it''s.ini:/root/pitain-presets.ini:ro'`) {
		t.Fatalf("override should escape the single quote, got %q", string(data))
	}
}

func TestWriteVolumeOverride(t *testing.T) {
	path, err := podman.WriteVolumeOverride("pitain", []string{"~/.gitconfig:/root/.gitconfig:ro", "/data/models:/models:ro"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer os.Remove(path)
	want := "services:\n  pitain:\n    volumes:\n" +
		"      - '~/.gitconfig:/root/.gitconfig:ro'\n" +
		"      - '/data/models:/models:ro'\n"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != want {
		t.Fatalf("override content = %q, want %q", string(data), want)
	}
}

func TestWriteVolumeOverrideEscapesQuote(t *testing.T) {
	path, err := podman.WriteVolumeOverride("ollama", []string{"/home/it's:/models:ro"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer os.Remove(path)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(data), `'/home/it''s:/models:ro'`) {
		t.Fatalf("override should escape the single quote, got %q", string(data))
	}
}

func TestWriteEnvironmentOverrideList(t *testing.T) {
	node := envNode(t, "environment:\n  - DEBUG\n  - API_KEY=${API_KEY}")
	path, err := podman.WriteEnvironmentOverride(node)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer os.Remove(path)
	want := "services:\n  pitain:\n    environment:\n" +
		"      - DEBUG\n" +
		"      - API_KEY=${API_KEY}\n"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != want {
		t.Fatalf("override content = %q, want %q", string(data), want)
	}
}

// The map form is indented the same way and passes through verbatim.
func TestWriteEnvironmentOverrideMap(t *testing.T) {
	node := envNode(t, "environment:\n  DEBUG: \"true\"\n  API_KEY: secret")
	path, err := podman.WriteEnvironmentOverride(node)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer os.Remove(path)
	want := "services:\n  pitain:\n    environment:\n" +
		"      DEBUG: \"true\"\n" +
		"      API_KEY: secret\n"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != want {
		t.Fatalf("override content = %q, want %q", string(data), want)
	}
}

// The file name must match the pitain-*.yaml temp pattern the app tests
// glob for, and the caller owns cleanup.
func TestWriteEnvironmentOverrideTempFile(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	node := envNode(t, "environment:\n  - DEBUG")
	path, err := podman.WriteEnvironmentOverride(node)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer os.Remove(path)
	if filepath.Dir(path) != tmp {
		t.Fatalf("override path %q not in TMPDIR %q", path, tmp)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("override file should exist after write: %v", err)
	}
}

func TestRealOutput(t *testing.T) {
	got, err := podman.Real{}.Output(nil, "echo", "hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "hello" {
		t.Fatalf("got %q, want hello", got)
	}
}

func TestRealOutputErrorCarriesCodeAndStderr(t *testing.T) {
	_, err := podman.Real{}.Output(nil, "sh", "-c", "echo oops >&2; exit 3")
	if err == nil {
		t.Fatal("expected error")
	}
	if code := podman.ExitCode(err); code != 3 {
		t.Fatalf("exit code = %d, want 3", code)
	}
	if !strings.Contains(err.Error(), "oops") {
		t.Fatalf("error %q should carry stderr", err)
	}
}

func TestExitCodePlainError(t *testing.T) {
	if code := podman.ExitCode(errors.New("boom")); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
}
