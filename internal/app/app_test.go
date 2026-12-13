package app_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/kcboschert/pitain/internal/app"
	"github.com/kcboschert/pitain/internal/config"
)

const (
	workDir   = "/srv/app"
	home      = "/home/tester"
	projName  = "pitain-app-dae668e4" // naming.Project("/srv/app")
	dirName   = "app"
	pitainDir = "/repo"
	depsFile  = pitainDir + "/compose.deps.yaml"
	agentFile = pitainDir + "/compose.agent.yaml"
	psKey     = "Output podman ps -q --filter name=pitain"
)

var (
	depsUpArgs = []string{"compose", "--profile", "llamacpp", "-p", "pitain-deps", "-f", depsFile, "up", "-d"}
	depsEnv    = []string{"LLAMACPP_FLAVOR=-cuda"}
)

func agentEnv() []string {
	return []string{
		"PITAIN_PROVIDER=llamacpp",
		"PITAIN_WORKDIR=" + workDir,
		"PITAIN_CONTAINER_NAME=" + projName,
		"PITAIN_DIR_NAME=" + dirName,
	}
}

type fakeCall struct {
	method string
	env    []string
	name   string
	args   []string
}

type codedError struct{ code int }

func (e codedError) Error() string { return "coded failure" }
func (e codedError) ExitCode() int { return e.code }

type fakeRunner struct {
	calls    []fakeCall
	outputs  map[string]string
	failErrs map[string]error
	// onCall, when set, runs before each command is recorded. Tests use it
	// to observe side effects (e.g. temp files) at call time.
	onCall func()
}

func callKey(method, name string, args []string) string {
	return method + " " + name + " " + strings.Join(args, " ")
}

func (f *fakeRunner) record(method string, env []string, name string, args []string) error {
	if f.onCall != nil {
		f.onCall()
	}
	f.calls = append(f.calls, fakeCall{method: method, env: env, name: name, args: args})
	if err, ok := f.failErrs[callKey(method, name, args)]; ok {
		return err
	}
	return nil
}

func (f *fakeRunner) Run(env []string, name string, args ...string) error {
	return f.record("Run", env, name, args)
}

func (f *fakeRunner) RunInteractive(env []string, name string, args ...string) error {
	return f.record("RunInteractive", env, name, args)
}

func (f *fakeRunner) Output(env []string, name string, args ...string) (string, error) {
	if err := f.record("Output", env, name, args); err != nil {
		return "", err
	}
	return f.outputs[callKey("Output", name, args)], nil
}

func newApp(r *fakeRunner, cfg config.Config) (app.App, *bytes.Buffer, *bytes.Buffer) {
	out := &bytes.Buffer{}
	errBuf := &bytes.Buffer{}
	a := app.App{
		Runner:  r,
		Cfg:     cfg,
		Assets:  func() (string, error) { return pitainDir, nil },
		WorkDir: workDir,
		Home:    home,
		Flavor:  "-cuda",
		Out:     out,
		Err:     errBuf,
	}
	return a, out, errBuf
}

// writePresets creates a real presets file and returns its absolute path.
func writePresets(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "presets.ini")
	if err := os.WriteFile(path, []byte("[*]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func assertCall(t *testing.T, f *fakeRunner, i int, want fakeCall) {
	t.Helper()
	if i >= len(f.calls) {
		t.Fatalf("call %d missing; got %d calls: %+v", i, len(f.calls), f.calls)
	}
	got := f.calls[i]
	if got.method != want.method || got.name != want.name ||
		!reflect.DeepEqual(got.args, want.args) || !reflect.DeepEqual(got.env, want.env) {
		t.Fatalf("call %d = %+v, want %+v", i, got, want)
	}
}

func TestUp(t *testing.T) {
	r := &fakeRunner{}
	a, out, errBuf := newApp(r, config.Config{Provider: "llamacpp"})
	if code := a.Run(nil); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	assertCall(t, r, 0, fakeCall{method: "Run", name: "podman", args: depsUpArgs, env: depsEnv})
	assertCall(t, r, 1, fakeCall{
		method: "Run", name: "podman",
		args: []string{"compose", "-p", projName, "-f", agentFile, "up", "-d"},
		env:  agentEnv(),
	})
	assertCall(t, r, 2, fakeCall{
		method: "RunInteractive", name: "podman",
		args: []string{"exec", "-it", projName, "/bin/bash"},
	})
	wantOut := "Starting shared dependencies (project: pitain-deps)...\n" +
		"Starting agent for: " + workDir + "\n" +
		"  project:   " + projName + "\n" +
		"  container: " + projName + "\n"
	if out.String() != wantOut {
		t.Fatalf("out = %q, want %q", out.String(), wantOut)
	}
	if errBuf.Len() != 0 {
		t.Fatalf("unexpected stderr: %q", errBuf.String())
	}
}

func TestUpDepsFailureShortCircuits(t *testing.T) {
	r := &fakeRunner{failErrs: map[string]error{callKey("Run", "podman", depsUpArgs): errors.New("boom")}}
	a, _, errBuf := newApp(r, config.Config{Provider: "llamacpp"})
	if code := a.Run(nil); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(errBuf.String(), "boom") {
		t.Fatalf("err = %q", errBuf.String())
	}
	if len(r.calls) != 1 {
		t.Fatalf("got %d calls, want 1 (short-circuit)", len(r.calls))
	}
}

func TestUpPassesExtraArgs(t *testing.T) {
	r := &fakeRunner{}
	a, _, _ := newApp(r, config.Config{Provider: "llamacpp"})
	a.Run([]string{"up", "--foo"})
	// deps and agent compose up both receive the extra args (e.g. --build).
	assertCall(t, r, 0, fakeCall{
		method: "Run", name: "podman",
		args: append(append([]string{}, depsUpArgs[:len(depsUpArgs)-2]...), "up", "-d", "--foo"),
		env:  depsEnv,
	})
	assertCall(t, r, 1, fakeCall{
		method: "Run", name: "podman",
		args: []string{"compose", "-p", projName, "-f", agentFile, "up", "-d", "--foo"},
		env:  agentEnv(),
	})
	// exec always opens a shell; extras do not reach it.
	assertCall(t, r, 2, fakeCall{
		method: "RunInteractive", name: "podman",
		args: []string{"exec", "-it", projName, "/bin/bash"},
	})
}

func TestDefaultCommandIsUp(t *testing.T) {
	r := &fakeRunner{}
	a, _, _ := newApp(r, config.Config{Provider: "llamacpp"})
	if code := a.Run(nil); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	assertCall(t, r, 0, fakeCall{method: "Run", name: "podman", args: depsUpArgs, env: depsEnv})
	if len(r.calls) != 3 {
		t.Fatalf("got %d calls, want 3", len(r.calls))
	}
}

func TestExec(t *testing.T) {
	r := &fakeRunner{}
	a, _, _ := newApp(r, config.Config{Provider: "llamacpp"})
	a.Run([]string{"exec"})
	assertCall(t, r, 0, fakeCall{
		method: "RunInteractive", name: "podman",
		args: []string{"exec", "-it", projName, "/bin/bash"},
	})
	if len(r.calls) != 1 {
		t.Fatalf("got %d calls, want 1", len(r.calls))
	}

	r2 := &fakeRunner{}
	a2, _, _ := newApp(r2, config.Config{Provider: "llamacpp"})
	a2.Run([]string{"exec", "ls", "-la"})
	assertCall(t, r2, 0, fakeCall{
		method: "RunInteractive", name: "podman",
		args: []string{"exec", "-it", projName, "ls", "-la"},
	})
}

func TestDown(t *testing.T) {
	r := &fakeRunner{}
	a, out, _ := newApp(r, config.Config{Provider: "llamacpp"})
	if code := a.Run([]string{"down", "-v"}); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if want := "Stopping agent for: " + workDir + "\n"; out.String() != want {
		t.Fatalf("out = %q, want %q", out.String(), want)
	}
	assertCall(t, r, 0, fakeCall{
		method: "Run", name: "podman",
		args: []string{"compose", "-p", projName, "-f", agentFile, "down", "-v"},
		env:  agentEnv(),
	})
}

func TestDownallEmpty(t *testing.T) {
	r := &fakeRunner{outputs: map[string]string{psKey: ""}}
	a, out, _ := newApp(r, config.Config{Provider: "llamacpp"})
	if code := a.Run([]string{"downall"}); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	want := "Stopping all pi-tainers...\nNo pi-tainers found.\n"
	if out.String() != want {
		t.Fatalf("out = %q, want %q", out.String(), want)
	}
	for _, c := range r.calls {
		if c.method == "Run" {
			t.Fatalf("unexpected stop call: %+v", c)
		}
	}
}

func TestDownallStopsAllPitainContainers(t *testing.T) {
	r := &fakeRunner{outputs: map[string]string{psKey: "pitain-llamacpp\npitain-agent\n"}}
	a, _, _ := newApp(r, config.Config{Provider: "llamacpp"})
	if code := a.Run([]string{"downall"}); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	assertCall(t, r, 0, fakeCall{method: "Output", name: "podman", args: []string{"ps", "-q", "--filter", "name=pitain"}})
	assertCall(t, r, 1, fakeCall{method: "Run", name: "podman", args: []string{"stop", "pitain-llamacpp"}})
	assertCall(t, r, 2, fakeCall{method: "Run", name: "podman", args: []string{"stop", "pitain-agent"}})
}

func TestDepsLogsDowndeps(t *testing.T) {
	tests := []struct {
		cmd   string
		extra []string
		sub   []string
	}{
		{"deps", nil, []string{"up", "-d"}},
		{"logs", []string{"--tail", "5"}, []string{"logs", "-f", "--tail", "5"}},
		{"downdeps", nil, []string{"down"}},
	}
	for _, tt := range tests {
		t.Run(tt.cmd, func(t *testing.T) {
			r := &fakeRunner{}
			a, _, _ := newApp(r, config.Config{Provider: "llamacpp"})
			if code := a.Run(append([]string{tt.cmd}, tt.extra...)); code != 0 {
				t.Fatalf("exit = %d", code)
			}
			wantArgs := append([]string{"compose", "--profile", "llamacpp", "-p", "pitain-deps", "-f", depsFile}, tt.sub...)
			assertCall(t, r, 0, fakeCall{
				method: "Run", name: "podman",
				args: wantArgs,
				env:  depsEnv,
			})
			if len(r.calls) != 1 {
				t.Fatalf("got %d calls, want 1", len(r.calls))
			}
		})
	}
}

func TestPs(t *testing.T) {
	r := &fakeRunner{}
	a, _, _ := newApp(r, config.Config{Provider: "llamacpp"})
	if code := a.Run([]string{"ps", "extra"}); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	format := `table {{.Names}}\t{{.Status}}\t{{.Ports}}\t{{.Image}}`
	assertCall(t, r, 0, fakeCall{
		method: "Run", name: "podman",
		args: []string{"ps", "--filter", "name=pitain", "--format", format},
	})
	if !strings.Contains(format, `\t`) {
		t.Fatal("format should contain literal backslash-t")
	}
}

func TestUpdate(t *testing.T) {
	r := &fakeRunner{}
	a, _, _ := newApp(r, config.Config{Provider: "llamacpp"})
	if code := a.Run([]string{"update"}); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	assertCall(t, r, 0, fakeCall{
		method: "Run", name: "podman",
		args: []string{"compose", "--profile", "llamacpp", "-p", "pitain-deps", "-f", depsFile, "pull"},
		env:  depsEnv,
	})
	assertCall(t, r, 1, fakeCall{
		method: "Run", name: "podman",
		args: []string{"compose", "--profile", "llamacpp", "-p", projName, "-f", agentFile, "build", "--pull", "--no-cache"},
		env:  agentEnv(),
	})
}

func TestHelp(t *testing.T) {
	for _, cmd := range []string{"help", "-h", "--help"} {
		t.Run(cmd, func(t *testing.T) {
			r := &fakeRunner{}
			a, out, _ := newApp(r, config.Config{Provider: "llamacpp"})
			if code := a.Run([]string{cmd}); code != 0 {
				t.Fatalf("exit = %d", code)
			}
			if !strings.Contains(out.String(), "Usage: pitain [COMMAND]") ||
				!strings.Contains(out.String(), "update    Pull & rebuild pitain images") {
				t.Fatalf("out = %q", out.String())
			}
			if len(r.calls) != 0 {
				t.Fatalf("got %d runner calls, want 0", len(r.calls))
			}
		})
	}
}

func TestUnknownCommand(t *testing.T) {
	r := &fakeRunner{}
	a, out, errBuf := newApp(r, config.Config{Provider: "llamacpp"})
	if code := a.Run([]string{"bogus"}); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(errBuf.String(), "Unknown command: bogus") ||
		!strings.Contains(errBuf.String(), "Usage: pitain [COMMAND]") {
		t.Fatalf("err = %q", errBuf.String())
	}
	if out.Len() != 0 {
		t.Fatalf("usage should go to stderr, got stdout %q", out.String())
	}
}

func TestOverrideAddedToDeps(t *testing.T) {
	r := &fakeRunner{}
	a, _, _ := newApp(r, config.Config{Provider: "llamacpp", LlamacppPresetsFile: writePresets(t)})
	if code := a.Run([]string{"deps"}); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	args := r.calls[0].args
	// compose --profile llamacpp -p pitain-deps -f depsFile -f override up -d
	if len(args) != 11 || args[7] != "-f" || args[8] == "" {
		t.Fatalf("args = %q, want override -f after deps file", args)
	}
	if _, err := os.Stat(args[8]); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("override file should be removed after Run: %v", err)
	}
}

// The presets override file is only needed by deps commands. A non-deps
// command like ps must not create one, even when a presets file is set.
// The deps case doubles as a check that the observer can see the file.
func TestOverrideWrittenOnlyForDepsCommands(t *testing.T) {
	presets := writePresets(t)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	observe := func() bool {
		m, err := filepath.Glob(filepath.Join(tmp, "pitain-*.yaml"))
		return err == nil && len(m) > 0
	}

	sawPs := false
	rPs := &fakeRunner{onCall: func() {
		if observe() {
			sawPs = true
		}
	}}
	aPs, _, _ := newApp(rPs, config.Config{Provider: "llamacpp", LlamacppPresetsFile: presets})
	if code := aPs.Run([]string{"ps"}); code != 0 {
		t.Fatalf("ps exit = %d", code)
	}
	if sawPs {
		t.Fatal("ps created an override file")
	}

	sawDeps := false
	rDeps := &fakeRunner{onCall: func() {
		if observe() {
			sawDeps = true
		}
	}}
	aDeps, _, _ := newApp(rDeps, config.Config{Provider: "llamacpp", LlamacppPresetsFile: presets})
	if code := aDeps.Run([]string{"deps"}); code != 0 {
		t.Fatalf("deps exit = %d", code)
	}
	if !sawDeps {
		t.Fatal("deps did not create an override file")
	}
}

// When the config sets environment, the agent compose call gets an
// override file after the agent file, carrying the block verbatim, and
// the file is removed once the command finishes.
func TestOverrideAddedToAgent(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	var raw struct {
		Environment yaml.Node `yaml:"environment"`
	}
	if err := yaml.Unmarshal([]byte("environment:\n  - DEBUG\n"), &raw); err != nil {
		t.Fatal(err)
	}

	var content string
	r := &fakeRunner{onCall: func() {
		m, err := filepath.Glob(filepath.Join(tmp, "pitain-*.yaml"))
		if err != nil || len(m) != 1 {
			return
		}
		data, err := os.ReadFile(m[0])
		if err == nil {
			content = string(data)
		}
	}}
	a, _, _ := newApp(r, config.Config{Provider: "llamacpp", Environment: raw.Environment})
	if code := a.Run([]string{"down"}); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	args := r.calls[0].args
	// compose -p proj -f agentFile -f override down
	if len(args) != 8 || args[5] != "-f" || args[6] == "" {
		t.Fatalf("args = %q, want override -f after agent file", args)
	}
	want := "services:\n  pitain:\n    environment:\n      - DEBUG\n"
	if content != want {
		t.Fatalf("override content = %q, want %q", content, want)
	}
	if _, err := os.Stat(args[6]); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("override file should be removed after Run: %v", err)
	}
}

func TestPiVolumesAddedToAgent(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)

	var content string
	r := &fakeRunner{onCall: func() {
		m, err := filepath.Glob(filepath.Join(tmp, "pitain-*.yaml"))
		if err != nil || len(m) != 1 {
			return
		}
		data, err := os.ReadFile(m[0])
		if err == nil {
			content = string(data)
		}
	}}
	a, _, _ := newApp(r, config.Config{
		Provider: "llamacpp",
		PiVolumes: []string{"~/.gitconfig:/root/.gitconfig:ro"},
	})
	if code := a.Run([]string{"down"}); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	args := r.calls[0].args
	// compose -p proj -f agentFile -f override down
	if len(args) != 8 || args[5] != "-f" || args[6] == "" {
		t.Fatalf("args = %q, want override -f after agent file", args)
	}
	want := "services:\n  pitain:\n    volumes:\n      - '~/.gitconfig:/root/.gitconfig:ro'\n"
	if content != want {
		t.Fatalf("override content = %q, want %q", content, want)
	}
	if _, err := os.Stat(args[6]); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("override file should be removed after Run: %v", err)
	}
}

func TestPiVolumesEmptyWritesNoOverride(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	r := &fakeRunner{}
	a, _, _ := newApp(r, config.Config{Provider: "llamacpp", PiVolumes: []string{}})
	if code := a.Run([]string{"down"}); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	m, err := filepath.Glob(filepath.Join(tmp, "pitain-*.yaml"))
	if err != nil || len(m) != 0 {
		t.Fatalf("empty pi_volumes must not create an override file: %v", m)
	}
}

func TestProviderVolumesAddedToDeps(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)

	var content string
	r := &fakeRunner{onCall: func() {
		m, err := filepath.Glob(filepath.Join(tmp, "pitain-*.yaml"))
		if err != nil || len(m) != 1 {
			return
		}
		data, err := os.ReadFile(m[0])
		if err == nil {
			content = string(data)
		}
	}}
	a, _, _ := newApp(r, config.Config{
		Provider:        "ollama",
		ProviderVolumes: []string{"/data/models:/models:ro"},
	})
	if code := a.Run([]string{"deps"}); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	args := r.calls[0].args
	// compose --profile ollama -p pitain-deps -f depsFile -f override up -d
	if len(args) != 11 || args[7] != "-f" || args[8] == "" {
		t.Fatalf("args = %q, want override -f after deps file", args)
	}
	want := "services:\n  ollama:\n    volumes:\n      - '/data/models:/models:ro'\n"
	if content != want {
		t.Fatalf("override content = %q, want %q", content, want)
	}
	if _, err := os.Stat(args[8]); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("override file should be removed after Run: %v", err)
	}
}

func TestDepsPresetsFileMissing(t *testing.T) {
	r := &fakeRunner{}
	a, _, errBuf := newApp(r, config.Config{Provider: "llamacpp", LlamacppPresetsFile: "/nonexistent/presets.ini"})
	if code := a.Run([]string{"deps"}); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(errBuf.String(), "not found") {
		t.Fatalf("err = %q, want 'not found'", errBuf.String())
	}
	if len(r.calls) != 0 {
		t.Fatalf("got %d runner calls, want 0 (must fail before podman)", len(r.calls))
	}
}

func TestDepsPresetsFileRelative(t *testing.T) {
	r := &fakeRunner{}
	a, _, errBuf := newApp(r, config.Config{Provider: "llamacpp", LlamacppPresetsFile: "presets.ini"})
	if code := a.Run([]string{"deps"}); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(errBuf.String(), "absolute path") {
		t.Fatalf("err = %q, want 'absolute path'", errBuf.String())
	}
}

func TestDepsPresetsFileTildeExpansion(t *testing.T) {
	homeDir := t.TempDir()
	presets := filepath.Join(homeDir, "presets.ini")
	if err := os.WriteFile(presets, []byte("[*]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &fakeRunner{}
	a, _, _ := newApp(r, config.Config{Provider: "llamacpp", LlamacppPresetsFile: "~/presets.ini"})
	a.Home = homeDir
	if code := a.Run([]string{"deps"}); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if len(r.calls) != 1 {
		t.Fatalf("got %d runner calls, want 1", len(r.calls))
	}
}

func TestCommandErrorExitCode(t *testing.T) {
	r := &fakeRunner{failErrs: map[string]error{
		callKey("Run", "podman", depsUpArgs): codedError{42},
	}}
	a, _, errBuf := newApp(r, config.Config{Provider: "llamacpp"})
	if code := a.Run(nil); code != 42 {
		t.Fatalf("exit = %d, want 42", code)
	}
	if !strings.Contains(errBuf.String(), "coded failure") {
		t.Fatalf("err = %q", errBuf.String())
	}
}

// Compose commands need the runtime files; a failing assets provider
// must stop them before any podman call. Read-only commands must keep
// working even when the provider fails.
func TestComposeRequiresAssets(t *testing.T) {
	dirErr := errors.New("assets unavailable")

	r := &fakeRunner{}
	a, _, errBuf := newApp(r, config.Config{Provider: "llamacpp"})
	a.Assets = func() (string, error) { return "", dirErr }
	if code := a.Run([]string{"up"}); code != 1 {
		t.Fatalf("up exit = %d, want 1", code)
	}
	if !strings.Contains(errBuf.String(), "assets unavailable") {
		t.Fatalf("err = %q", errBuf.String())
	}
	if len(r.calls) != 0 {
		t.Fatalf("got %d runner calls, want 0", len(r.calls))
	}

	for _, cmd := range []string{"help", "ps", "downall", "exec"} {
		r2 := &fakeRunner{outputs: map[string]string{psKey: ""}}
		a2, _, _ := newApp(r2, config.Config{Provider: "llamacpp"})
		a2.Assets = func() (string, error) { return "", dirErr }
		if code := a2.Run([]string{cmd}); code != 0 {
			t.Fatalf("%s exit = %d, want 0", cmd, code)
		}
	}
}

// Every runner call site must use the configured backend: deps and agent
// compose (Run), exec (RunInteractive), ps (Run), downall (Output + Run).
func TestDockerBackendFlowsThroughAllCallSites(t *testing.T) {
	r := &fakeRunner{outputs: map[string]string{
		"Output docker ps -q --filter name=pitain": "pitain-agent",
	}}
	a, _, _ := newApp(r, config.Config{Provider: "llamacpp", ContainerBackend: "docker"})
	for _, cmd := range [][]string{{"up"}, {"ps"}, {"downall"}} {
		if code := a.Run(cmd); code != 0 {
			t.Fatalf("%v: exit = %d", cmd, code)
		}
	}
	if len(r.calls) != 6 {
		t.Fatalf("got %d calls, want 6: %+v", len(r.calls), r.calls)
	}
	for _, c := range r.calls {
		if c.name != "docker" {
			t.Fatalf("call used %q, want docker: %+v", c.name, c)
		}
	}
}
