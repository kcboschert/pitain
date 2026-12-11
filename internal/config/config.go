// Package config loads pitain's optional YAML config file.
package config

import (
	"errors"
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

// Config is the parsed pitain config.
type Config struct {
	// Provider is "llamacpp" or "ollama".
	Provider string
	// LlamacppPresetsFile is a host path to an INI presets file for the
	// llama.cpp router server; empty means the image's default command.
	LlamacppPresetsFile string
}

const defaultProvider = "llamacpp"

type rawConfig struct {
	Provider            string `yaml:"provider"`
	LlamacppPresetsFile string `yaml:"llamacpp_presets_file"`
}

// Load reads the config at path. A missing file yields the defaults
// (provider "llamacpp", no args). A malformed file is an error — bash
// silently fell back to the default; this is an intentional change.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Config{Provider: defaultProvider}, nil
	}
	if err != nil {
		return Config{}, err
	}
	var raw rawConfig
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return Config{}, fmt.Errorf("parsing %s: %w", path, err)
	}
	// An empty provider (including a YAML null, which unmarshals to "")
	// means the default. Bash's yq printed the literal string "null" and
	// was special-cased; Go's parser does not, so no such check is needed.
	provider := raw.Provider
	if provider == "" {
		provider = defaultProvider
	}
	if provider != "llamacpp" && provider != "ollama" {
		return Config{}, fmt.Errorf("Invalid provider '%s' in %s. Must be 'llamacpp' or 'ollama'.", provider, path)
	}
	return Config{Provider: provider, LlamacppPresetsFile: raw.LlamacppPresetsFile}, nil
}
