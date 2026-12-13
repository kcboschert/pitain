// Package podman wraps the podman CLI: a Runner interface for command
// dispatch, an os/exec-backed implementation, and compose argument helpers.
package podman

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"go.yaml.in/yaml/v3"
)

// DepsProject is the shared compose project name for the dependency services.
const DepsProject = "pitain-deps"

// Runner executes external commands. env entries are appended to the
// process environment. RunInteractive wires the terminal's stdin/stdout/
// stderr, for "podman exec -it" sessions.
type Runner interface {
	Run(env []string, name string, args ...string) error
	RunInteractive(env []string, name string, args ...string) error
	Output(env []string, name string, args ...string) (string, error)
}

// Real runs commands via os/exec. No signal handlers are registered, so
// Ctrl+C reaches child processes through the foreground process group,
// same as the bash script.
type Real struct{}

func (Real) Run(env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (Real) RunInteractive(env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (Real) Output(env []string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// ComposeArgs builds the podman compose arguments: profile, project,
// files, then the subcommand and its args. An empty profile omits the
// --profile flag (the agent project has no profiles; bash omitted it too).
func ComposeArgs(profile, project string, files []string, sub []string) []string {
	args := []string{"compose"}
	if profile != "" {
		args = append(args, "--profile", profile)
	}
	args = append(args, "-p", project)
	for _, f := range files {
		args = append(args, "-f", f)
	}
	return append(args, sub...)
}

// PresetContainerPath is where the presets file is mounted inside the
// llama.cpp container.
const PresetContainerPath = "/root/pitain-presets.ini"

// WritePresetOverride writes a compose override file that bind-mounts the
// host presets file read-only into the llama.cpp container and points the
// server at it with --models-preset, so it starts in router mode. It
// returns the temp file's path; the caller removes the file when done.
// List items are single-quoted with ' doubled (YAML escaping).
func WritePresetOverride(hostPath string) (string, error) {
	f, err := os.CreateTemp("", "pitain-*.yaml")
	if err != nil {
		return "", err
	}
	volume := hostPath + ":" + PresetContainerPath + ":ro"
	var buf strings.Builder
	buf.WriteString("services:\n  llamacpp:\n    command:\n")
	buf.WriteString("      - '--models-preset'\n")
	buf.WriteString("      - '" + PresetContainerPath + "'\n")
	buf.WriteString("    volumes:\n")
	buf.WriteString("      - '" + strings.ReplaceAll(volume, "'", "''") + "'\n")
	if _, err := f.WriteString(buf.String()); err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// WriteVolumeOverride writes a compose override file that appends the
// given volume strings to a service's volumes list. Each string is
// single-quoted with ' doubled (YAML escaping), like WritePresetOverride.
// Compose appends override volumes to the base file's list. It returns
// the temp file's path; the caller removes the file when done.
func WriteVolumeOverride(service string, volumes []string) (string, error) {
	f, err := os.CreateTemp("", "pitain-*.yaml")
	if err != nil {
		return "", err
	}
	var buf strings.Builder
	buf.WriteString("services:\n  " + service + ":\n    volumes:\n")
	for _, v := range volumes {
		buf.WriteString("      - '" + strings.ReplaceAll(v, "'", "''") + "'\n")
	}
	if _, err := f.WriteString(buf.String()); err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// WriteEnvironmentOverride writes a compose override file that adds the
// config's environment block to the agent service, verbatim: list or map
// form, bare names and ${...} interpolation are all left for compose to
// interpret at run time. It returns the temp file's path; the caller
// removes the file when done.
func WriteEnvironmentOverride(env yaml.Node) (string, error) {
	block, err := yaml.Marshal(env)
	if err != nil {
		return "", err
	}
	var buf strings.Builder
	buf.WriteString("services:\n  pitain:\n    environment:\n")
	for _, line := range strings.Split(strings.TrimRight(string(block), "\n"), "\n") {
		buf.WriteString("      ")
		buf.WriteString(line)
		buf.WriteString("\n")
	}
	f, err := os.CreateTemp("", "pitain-*.yaml")
	if err != nil {
		return "", err
	}
	if _, err := f.WriteString(buf.String()); err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// ExitCoder matches errors that carry a process exit code;
// *exec.ExitError implements it.
type ExitCoder interface {
	ExitCode() int
}

// ExitCode extracts a command's exit code from err, defaulting to 1.
func ExitCode(err error) int {
	var coder ExitCoder
	if errors.As(err, &coder) {
		return coder.ExitCode()
	}
	return 1
}
