// Package assets materializes pitain's embedded runtime files on disk.
package assets

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/kcboschert/pitain"
)

const stampName = "assets.sha256"

// Dir returns the directory the embedded assets are extracted to:
// the user cache directory plus "pitain".
func Dir() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cache, "pitain"), nil
}

// Ensure returns the directory holding pitain's runtime files, extracting
// the embedded assets there when the stamp is missing or stale. PITAIN_DIR
// wins: when set, it is returned untouched and nothing is extracted.
func Ensure() (string, error) {
	if dir := os.Getenv("PITAIN_DIR"); dir != "" {
		return dir, nil
	}
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	sum, err := hash()
	if err != nil {
		return "", err
	}
	stamp := filepath.Join(dir, stampName)
	if got, err := os.ReadFile(stamp); err == nil && string(got) == sum {
		return dir, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := extract(dir); err != nil {
		return "", err
	}
	// The stamp is written last: a killed extract leaves the old stamp
	// behind, so the next run re-extracts instead of trusting partial files.
	if err := atomicWrite(stamp, []byte(sum)); err != nil {
		return "", err
	}
	return dir, nil
}

// hash returns a sha256 over every embedded file: path and content in
// WalkDir order, so it changes whenever any asset changes.
func hash() (string, error) {
	h := sha256.New()
	err := fs.WalkDir(pitain.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := pitain.FS.ReadFile(path)
		if err != nil {
			return err
		}
		h.Write([]byte(path))
		h.Write(data)
		return nil
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// extract writes every embedded file under dir.
func extract(dir string) error {
	return fs.WalkDir(pitain.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := pitain.FS.ReadFile(path)
		if err != nil {
			return err
		}
		dest := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		return atomicWrite(dest, data)
	})
}

// atomicWrite writes data to path via a temp file in the same directory
// and a rename, so readers never see a half-written file.
func atomicWrite(path string, data []byte) error {
	tmp := fmt.Sprintf("%s.%d.tmp", path, os.Getpid())
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}
