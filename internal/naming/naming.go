// Package naming derives stable podman project and container names for
// pitain agent containers.
package naming

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
)

// Project returns the project/container name for a work directory:
// "pitain-<lowercased basename>-<first 8 hex chars of sha256 of the
// absolute path>". The path hash keeps projects with the same name in
// different directories from colliding.
func Project(dir string) string {
	abs := dir
	if resolved, err := filepath.Abs(dir); err == nil {
		abs = resolved
	}
	name := strings.ToLower(filepath.Base(abs))
	sum := sha256.Sum256([]byte(abs))
	return "pitain-" + name + "-" + hex.EncodeToString(sum[:])[:8]
}