package podman_test

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/kcboschert/pitain/internal/podman"
)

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

func TestWriteOverride(t *testing.T) {
	path, err := podman.WriteOverride([]string{"-m", "it's", "--port", "8081"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer os.Remove(path)
	want := "services:\n  llamacpp:\n    command:\n" +
		"      - '-m'\n      - 'it''s'\n      - '--port'\n      - '8081'\n"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != want {
		t.Fatalf("override content = %q, want %q", string(data), want)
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