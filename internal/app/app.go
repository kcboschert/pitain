// Package app implements pitain's CLI: command dispatch and the
// podman compose orchestration behind each subcommand.
package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/kcboschert/pitain/internal/config"
	"github.com/kcboschert/pitain/internal/naming"
	"github.com/kcboschert/pitain/internal/podman"
)

// App wires everything Run needs.
type App struct {
	Runner       podman.Runner
	Cfg          config.Config
	PitainDir    string // may be "" if resolution failed
	PitainDirErr error  // set when resolution failed; compose commands fail with it
	WorkDir      string // absolute cwd
	Flavor       string // LLAMACPP_FLAVOR suffix, may be ""
	Out, Err     io.Writer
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
// args[1:] are passed through to podman, like the bash script. It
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

	// The override file is written up front, like the bash script, even
	// for commands that don't use it.
	var overrideFile string
	if len(a.Cfg.LlamacppArgs) > 0 {
		path, err := podman.WriteOverride(a.Cfg.LlamacppArgs)
		if err != nil {
			return a.fail(err)
		}
		overrideFile = path
		defer os.Remove(overrideFile)
	}

	switch cmd {
	case "-h", "--help", "help":
		fmt.Fprint(a.Out, usageText)
		return 0
	case "up":
		return a.cmdUp(extras, overrideFile)
	case "exec":
		return a.cmdExec(extras)
	case "down":
		return a.cmdDown(extras)
	case "downall":
		return a.cmdDownall()
	case "deps":
		return a.cmdDeps([]string{"up", "-d"}, extras, overrideFile)
	case "logs":
		return a.cmdDeps([]string{"logs", "-f"}, extras, overrideFile)
	case "downdeps":
		return a.cmdDeps([]string{"down"}, extras, overrideFile)
	case "ps":
		return a.cmdPs()
	case "update":
		return a.cmdUpdate(overrideFile)
	default:
		fmt.Fprintf(a.Err, "Unknown command: %s\n", cmd)
		fmt.Fprint(a.Err, usageText)
		return 1
	}
}

func (a App) cmdUp(extras []string, overrideFile string) int {
	if a.PitainDirErr != nil {
		return a.fail(a.PitainDirErr)
	}
	fmt.Fprintf(a.Out, "Starting shared dependencies (project: %s)...\n", podman.DepsProject)
	if code := a.runDeps(a.Cfg.Provider, append([]string{"up", "-d"}, extras...), overrideFile); code != 0 {
		return code
	}
	name := naming.Project(a.WorkDir)
	fmt.Fprintf(a.Out, "Starting agent for: %s\n", a.WorkDir)
	fmt.Fprintf(a.Out, "  project:   %s\n", name)
	fmt.Fprintf(a.Out, "  container: %s\n", name)
	if code := a.runAgent("", append([]string{"up", "-d"}, extras...)); code != 0 {
		return code
	}
	return a.execShell(extras)
}

func (a App) cmdExec(extras []string) int {
	return a.execShell(extras)
}

// execShell opens a terminal in the agent, or runs the given command.
// Like bash, extras reach exec even when they were also passed to
// compose up (the "${@:-/bin/bash}" quirk).
func (a App) execShell(extras []string) int {
	name := naming.Project(a.WorkDir)
	cmdArgs := append([]string{"exec", "-it", name}, extras...)
	if len(extras) == 0 {
		cmdArgs = append(cmdArgs, "/bin/bash")
	}
	if err := a.Runner.RunInteractive(nil, "podman", cmdArgs...); err != nil {
		return a.fail(err)
	}
	return 0
}

func (a App) cmdDown(extras []string) int {
	if a.PitainDirErr != nil {
		return a.fail(a.PitainDirErr)
	}
	fmt.Fprintf(a.Out, "Stopping agent for: %s\n", a.WorkDir)
	return a.runAgent("", append([]string{"down"}, extras...))
}

func (a App) cmdDownall() int {
	fmt.Fprintf(a.Out, "Stopping all pi-tainers...\n")
	out, err := a.Runner.Output(nil, "podman", "ps", "-q", "--filter", "name=pitain")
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
		if err := a.Runner.Run(nil, "podman", "stop", line); err != nil {
			return a.fail(err)
		}
	}
	return 0
}

func (a App) cmdDeps(sub []string, extras []string, overrideFile string) int {
	if a.PitainDirErr != nil {
		return a.fail(a.PitainDirErr)
	}
	return a.runDeps(a.Cfg.Provider, append(append([]string{}, sub...), extras...), overrideFile)
}

func (a App) cmdPs() int {
	// The format arg keeps literal backslash-t, like bash's single quotes.
	format := `table {{.Names}}\t{{.Status}}\t{{.Ports}}\t{{.Image}}`
	if err := a.Runner.Run(nil, "podman", "ps", "--filter", "name=pitain", "--format", format); err != nil {
		return a.fail(err)
	}
	return 0
}

func (a App) cmdUpdate(overrideFile string) int {
	if a.PitainDirErr != nil {
		return a.fail(a.PitainDirErr)
	}
	if code := a.runDeps(a.Cfg.Provider, []string{"pull"}, overrideFile); code != 0 {
		return code
	}
	// update is the only agent invocation that passes --profile (bash).
	return a.runAgent(a.Cfg.Provider, []string{"build", "--pull", "--no-cache"})
}

func (a App) runDeps(profile string, sub []string, overrideFile string) int {
	files := []string{filepath.Join(a.PitainDir, "compose.deps.yaml")}
	if overrideFile != "" {
		files = append(files, overrideFile)
	}
	args := podman.ComposeArgs(profile, podman.DepsProject, files, sub)
	if err := a.Runner.Run([]string{"LLAMACPP_FLAVOR=" + a.Flavor}, "podman", args...); err != nil {
		return a.fail(err)
	}
	return 0
}

func (a App) runAgent(profile string, sub []string) int {
	name := naming.Project(a.WorkDir)
	files := []string{filepath.Join(a.PitainDir, "compose.agent.yaml")}
	args := podman.ComposeArgs(profile, name, files, sub)
	if err := a.Runner.Run(a.agentEnv(), "podman", args...); err != nil {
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
		"PITAIN_CONTAINER_NAME=" + naming.Project(a.WorkDir),
		"PITAIN_DIR_NAME=" + strings.ToLower(filepath.Base(a.WorkDir)),
	}
}

func (a App) fail(err error) int {
	fmt.Fprintf(a.Err, "%v\n", err)
	return podman.ExitCode(err)
}