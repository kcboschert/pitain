// Command pitain runs pi coding-agent containers alongside a shared
// local inference provider (llama.cpp or Ollama) via podman compose.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/kcboschert/pitain/internal/app"
	"github.com/kcboschert/pitain/internal/config"
	"github.com/kcboschert/pitain/internal/flavor"
	"github.com/kcboschert/pitain/internal/podman"
)

// shellExecer adapts os/exec and filepath.Glob to flavor.Execer.
type shellExecer struct{}

func (shellExecer) LookPath(file string) (string, error) { return exec.LookPath(file) }

func (shellExecer) Output(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	return string(out), err
}

func (shellExecer) Glob(pattern string) ([]string, error) { return filepath.Glob(pattern) }

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	cfg, err := config.Load(filepath.Join(home, ".config", "pitain.yaml"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	host := flavor.Probe(shellExecer{})
	suffix := flavor.Suffix(os.Getenv("LLAMA_BACKEND"), host)

	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	// Resolution failure is not fatal here: only compose commands fail
	// with it, so help/ps/downall/exec keep working from any directory.
	pitainDir, dirErr := app.ResolvePitainDir(os.Getenv, exeDir)

	if cfg.Provider == "ollama" {
		models := os.Getenv("OLLAMA_MODELS")
		if models == "" {
			models = "/usr/share/ollama/.ollama/models"
		}
		if err := app.EnsureOllamaDir(models, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}

	workDir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	a := app.App{
		Runner:       podman.Real{},
		Cfg:          cfg,
		PitainDir:    pitainDir,
		PitainDirErr: dirErr,
		WorkDir:      workDir,
		Flavor:       suffix,
		Out:          os.Stdout,
		Err:          os.Stderr,
	}
	os.Exit(a.Run(os.Args[1:]))
}