// Package config loads pitain's optional YAML config file.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Config is the parsed pitain config.
type Config struct {
	// Provider is "llamacpp" or "ollama".
	Provider string
	// LlamacppArgs are the llama.cpp server args as words; empty means
	// the image's default command.
	LlamacppArgs []string
}

const defaultProvider = "llamacpp"

type rawConfig struct {
	Provider     string `yaml:"provider"`
	LlamacppArgs any    `yaml:"llamacpp_args"`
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
	return Config{Provider: provider, LlamacppArgs: words(raw.LlamacppArgs)}, nil
}

// words turns a config value into server-arg words: a string is split on
// whitespace; a list contributes one word per item.
func words(v any) []string {
	switch t := v.(type) {
	case nil:
		return nil
	case string:
		return strings.Fields(t)
	case []any:
		var out []string
		for _, item := range t {
			if s := strings.TrimSpace(fmt.Sprint(item)); s != "" {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}