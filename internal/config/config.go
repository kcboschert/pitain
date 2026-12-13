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
	// ContainerBackend is "podman" or "docker": the container CLI pitain
	// drives. Podman and Docker expose a compatible CLI for everything
	// pitain uses, so the two are interchangeable.
	ContainerBackend string
	// Environment is the raw YAML node for the environment key, kept
	// exactly as written so compose can interpret it (list or map form,
	// ${...} interpolation included). Zero when the key is absent or null.
	Environment yaml.Node
	// PiVolumes are extra bind mounts for the agent container, passed
	// through to compose verbatim (compose-style volume strings). Nil when
	// the key is absent or null.
	PiVolumes []string
	// ProviderVolumes are extra bind mounts for the active provider
	// container (llamacpp or ollama), passed through the same way. Nil when
	// the key is absent or null.
	ProviderVolumes []string
}

const defaultProvider = "llamacpp"
const defaultContainerBackend = "podman"

type rawConfig struct {
	Provider            string    `yaml:"provider"`
	LlamacppPresetsFile string    `yaml:"llamacpp_presets_file"`
	ContainerBackend    string    `yaml:"container_backend"`
	Environment         yaml.Node `yaml:"environment"`
	PiVolumes           []string  `yaml:"pi_volumes"`
	ProviderVolumes     []string  `yaml:"provider_volumes"`
}

// Load reads the config at path. A missing file yields the defaults
// (provider "llamacpp", no args). A malformed file is an error — bash
// silently fell back to the default; this is an intentional change.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Config{Provider: defaultProvider, ContainerBackend: defaultContainerBackend}, nil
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
	backend := raw.ContainerBackend
	if backend == "" {
		backend = defaultContainerBackend
	}
	if backend != "podman" && backend != "docker" {
		return Config{}, fmt.Errorf("Invalid container_backend '%s' in %s. Must be 'podman' or 'docker'.", backend, path)
	}
	return Config{
		Provider:            provider,
		LlamacppPresetsFile: raw.LlamacppPresetsFile,
		ContainerBackend:    backend,
		Environment:         raw.Environment,
		PiVolumes:           raw.PiVolumes,
		ProviderVolumes:     raw.ProviderVolumes,
	}, nil
}

// HasEnvironment reports whether the config file set environment to a
// non-null value. An absent key leaves the node zero; an explicit null
// carries the !!null tag. Both mean "no override".
func (c Config) HasEnvironment() bool {
	return c.Environment.Kind != 0 && c.Environment.Tag != "!!null"
}
