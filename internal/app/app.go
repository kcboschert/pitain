// Package app implements pitain's CLI: command dispatch and the
// container compose orchestration behind each subcommand.
package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/kcboschert/pitain/internal/config"
	"github.com/kcboschert/pitain/internal/podman"
)

// App wires everything Run needs.
type App struct {
	Runner podman.Runner
	Cfg    config.Config
	// Assets returns the directory holding the runtime files (compose
	// files, Dockerfile). Only compose commands call it; read-only
	// commands never touch the assets.
	Assets   func() (string, error)
	WorkDir  string // absolute cwd
	Home     string // user home dir, used to expand ~ in file paths
	Flavor   string // LLAMACPP_FLAVOR suffix, may be ""
	Out, Err io.Writer
}

const usageText = `Usage: pitain [COMMAND]

  deps      Start the shared dependency services
  down      Stop the agent for this directory
  downall   Stop ALL pi-tainers
  downdeps  Stop the shared dependency services
  exec      Open a shell in the running agent (pass a command to run it instead)
  logs      Tail the shared dependency logs
  ps        List running pi-tainers
  up        Start the agent, shared dependencies, and exec (default)
  update    Pull & rebuild pitain images
  help      Show this help message
`

// Run dispatches one command. args[0] is the command (default "up");
// args[1:] are passed through to the container CLI, like the bash script. It
// returns the process exit code.
func (a App) Run(args []string) int {
	cmd := "up"
	var extras []string
	if len(args) > 0 {
		cmd = args[0]
	}
	if len(args) > 1 {
		extras = args[1:]
	}

	switch cmd {
	case "-h", "--help", "help":
		fmt.Fprint(a.Out, usageText)
		return 0
	case "up":
		return a.cmdUp(extras)
	case "exec":
		return a.cmdExec(extras)
	case "down":
		return a.cmdDown(extras)
	case "downall":
		return a.cmdDownall()
	case "deps":
		return a.cmdDeps([]string{"up", "-d"}, extras)
	case "logs":
		return a.cmdDeps([]string{"logs", "-f"}, extras)
	case "downdeps":
		return a.cmdDeps([]string{"down"}, extras)
	case "ps":
		return a.cmdPs()
	case "update":
		return a.cmdUpdate()
	default:
		fmt.Fprintf(a.Err, "Unknown command: %s\n", cmd)
		fmt.Fprint(a.Err, usageText)
		return 1
	}
}

func (a App) cmdUp(extras []string) int {
	if _, err := a.Assets(); err != nil {
		return a.fail(err)
	}
	fmt.Fprintf(a.Out, "Starting shared dependencies (project: %s)...\n", podman.DepsProject)
	if code := a.runDeps(a.Cfg.Provider, append([]string{"up", "-d"}, extras...)); code != 0 {
		return code
	}
	name := Project(a.WorkDir)
	fmt.Fprintf(a.Out, "Starting agent for: %s\n", a.WorkDir)
	fmt.Fprintf(a.Out, "  project:   %s\n", name)
	fmt.Fprintf(a.Out, "  container: %s\n", name)
	if code := a.runAgent("", append([]string{"up", "-d"}, extras...)); code != 0 {
		return code
	}
	// up forwards extras to compose only; the shell is always a plain bash.
	return a.execShell(nil)
}

func (a App) cmdExec(extras []string) int {
	return a.execShell(extras)
}

// execShell opens a terminal in the agent, or runs the given command when
// extras are provided. The exec command forwards its extras here; up passes
// none (its extras go to compose only), so up always opens a shell.
func (a App) execShell(extras []string) int {
	name := Project(a.WorkDir)
	cmdArgs := append([]string{"exec", "-it", name}, extras...)
	if len(extras) == 0 {
		cmdArgs = append(cmdArgs, "/bin/bash")
	}
	if err := a.Runner.RunInteractive(nil, a.backend(), cmdArgs...); err != nil {
		return a.fail(err)
	}
	return 0
}

func (a App) cmdDown(extras []string) int {
	if _, err := a.Assets(); err != nil {
		return a.fail(err)
	}
	fmt.Fprintf(a.Out, "Stopping agent for: %s\n", a.WorkDir)
	return a.runAgent("", append([]string{"down"}, extras...))
}

func (a App) cmdDownall() int {
	fmt.Fprintf(a.Out, "Stopping all pi-tainers...\n")
	out, err := a.Runner.Output(nil, a.backend(), "ps", "-q", "--filter", "name=pitain")
	if err != nil {
		return a.fail(err)
	}
	if strings.TrimSpace(out) == "" {
		fmt.Fprintf(a.Out, "No pi-tainers found.\n")
		return 0
	}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if err := a.Runner.Run(nil, a.backend(), "stop", line); err != nil {
			return a.fail(err)
		}
	}
	return 0
}

func (a App) cmdDeps(sub []string, extras []string) int {
	if _, err := a.Assets(); err != nil {
		return a.fail(err)
	}
	return a.runDeps(a.Cfg.Provider, append(append([]string{}, sub...), extras...))
}

func (a App) cmdPs() int {
	// The format arg keeps literal backslash-t, like bash's single quotes.
	format := `table {{.Names}}\t{{.Status}}\t{{.Ports}}\t{{.Image}}`
	if err := a.Runner.Run(nil, a.backend(), "ps", "--filter", "name=pitain", "--format", format); err != nil {
		return a.fail(err)
	}
	return 0
}

func (a App) cmdUpdate() int {
	if _, err := a.Assets(); err != nil {
		return a.fail(err)
	}
	if code := a.runDeps(a.Cfg.Provider, []string{"pull"}); code != 0 {
		return code
	}
	// update is the only agent invocation that passes --profile (bash).
	return a.runAgent(a.Cfg.Provider, []string{"build", "--pull", "--no-cache"})
}

func (a App) runDeps(profile string, sub []string) int {
	dir, err := a.Assets()
	if err != nil {
		return a.fail(err)
	}
	files := []string{filepath.Join(dir, "compose.deps.yaml")}
	// The presets override is only needed by deps; write it here so
	// commands that don't run deps (ps, exec, ...) never create a temp file.
	if a.Cfg.LlamacppPresetsFile != "" {
		hostPath, err := resolvePresetsPath(a.Cfg.LlamacppPresetsFile, a.Home)
		if err != nil {
			return a.fail(err)
		}
		path, err := podman.WritePresetOverride(hostPath)
		if err != nil {
			return a.fail(err)
		}
		defer os.Remove(path)
		files = append(files, path)
	}
	// The provider_volumes override targets the active provider's service,
	// which is named the same as the profile (llamacpp or ollama).
	if len(a.Cfg.ProviderVolumes) > 0 {
		path, err := podman.WriteVolumeOverride(a.Cfg.Provider, a.Cfg.ProviderVolumes)
		if err != nil {
			return a.fail(err)
		}
		defer os.Remove(path)
		files = append(files, path)
	}
	args := podman.ComposeArgs(profile, podman.DepsProject, files, sub)
	if err := a.Runner.Run([]string{"LLAMACPP_FLAVOR=" + a.Flavor}, a.backend(), args...); err != nil {
		return a.fail(err)
	}
	return 0
}

// resolvePresetsPath expands a leading ~ and validates the presets file
// path: after expansion it must be absolute and name an existing file.
// home is the user's home directory, used to expand ~.
func resolvePresetsPath(raw, home string) (string, error) {
	p := raw
	switch {
	case p == "~":
		p = home
	case strings.HasPrefix(p, "~/"):
		p = filepath.Join(home, p[2:])
	}
	if !filepath.IsAbs(p) {
		return "", fmt.Errorf("llamacpp_presets_file must be an absolute path or start with ~: %q", raw)
	}
	fi, err := os.Stat(p)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("llamacpp_presets_file not found: %s", p)
		}
		return "", fmt.Errorf("llamacpp_presets_file: %w", err)
	}
	if fi.IsDir() {
		return "", fmt.Errorf("llamacpp_presets_file is a directory, want a file: %s", p)
	}
	return p, nil
}

func (a App) runAgent(profile string, sub []string) int {
	dir, err := a.Assets()
	if err != nil {
		return a.fail(err)
	}
	name := Project(a.WorkDir)
	files := []string{filepath.Join(dir, "compose.agent.yaml")}
	// The environment override is only needed by agent commands; write it
	// here so commands that don't run the agent never create a temp file.
	if a.Cfg.HasEnvironment() {
		path, err := podman.WriteEnvironmentOverride(a.Cfg.Environment)
		if err != nil {
			return a.fail(err)
		}
		defer os.Remove(path)
		files = append(files, path)
	}
	// The pi_volumes override is only needed by agent commands; same
	// rule: commands that don't run the agent never create a temp file.
	if len(a.Cfg.PiVolumes) > 0 {
		path, err := podman.WriteVolumeOverride("pitain", a.Cfg.PiVolumes)
		if err != nil {
			return a.fail(err)
		}
		defer os.Remove(path)
		files = append(files, path)
	}
	args := podman.ComposeArgs(profile, name, files, sub)
	if err := a.Runner.Run(a.agentEnv(), a.backend(), args...); err != nil {
		return a.fail(err)
	}
	return 0
}

// agentEnv mirrors the bash script's exported variables for every agent
// compose call; compose.agent.yaml interpolates all of them.
func (a App) agentEnv() []string {
	return []string{
		"PITAIN_PROVIDER=" + a.Cfg.Provider,
		"PITAIN_WORKDIR=" + a.WorkDir,
		"PITAIN_CONTAINER_NAME=" + Project(a.WorkDir),
		"PITAIN_DIR_NAME=" + strings.ToLower(filepath.Base(a.WorkDir)),
	}
}

// backend returns the container CLI binary to run. An empty backend
// (programmatically built config) defaults to podman.
func (a App) backend() string {
	if a.Cfg.ContainerBackend == "" {
		return "podman"
	}
	return a.Cfg.ContainerBackend
}

func (a App) fail(err error) int {
	fmt.Fprintf(a.Err, "%v\n", err)
	return podman.ExitCode(err)
}
