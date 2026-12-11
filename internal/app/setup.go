package app

import (
	"fmt"
	"io"
	"os"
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
