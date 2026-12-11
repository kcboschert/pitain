package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// EnsureOllamaDir creates the Ollama models directory when missing,
// printing the same messages as the bash script.
func EnsureOllamaDir(path string, out io.Writer) error {
	if _, err := os.Stat(path); err == nil {
		fmt.Fprintf(out, "Directory exists: %s\n", path)
		return nil
	}
	if err := os.MkdirAll(path, 0o755); err != nil {
		return err
	}
	fmt.Fprintf(out, "Creating directory: %s\n", path)
	return nil
}

// ResolvePitainDir finds the repo directory holding the compose files:
// the PITAIN_DIR env var wins; otherwise the directory of the executable
// if it holds compose.deps.yaml. It never fails for commands that don't
// need the compose files — the caller passes the error into App.
func ResolvePitainDir(getenv func(string) string, exeDir string) (string, error) {
	if dir := getenv("PITAIN_DIR"); dir != "" {
		return dir, nil
	}
	if _, err := os.Stat(filepath.Join(exeDir, "compose.deps.yaml")); err == nil {
		return exeDir, nil
	}
	return "", errors.New("could not find compose.deps.yaml; set PITAIN_DIR to the pitain repo directory")
}