# AGENT_TODO — deferred review findings

Backlog from the Go rewrite (branch `go-rewrite`). The fresh reviewer found no Critical or Important issues; these are the deferred Minors. Items 1 and 8 were suggested pre-release.

Context for the agent: tests run with `go test ./...` (67 passing at time of writing); `go vet ./...` is clean. podman is NOT installed in the dev container — live compose behavior can't be exercised there; verify against the reviewer's notes or a GPU host. TDD applies: each fix gets a failing test first.

## Behavioral divergences from bash

- [ ] **1. `pitain ""` should default to `up`** — `internal/app/app.go` `Run`. Bash used `cmd="${1:-up}"`, which substitutes for an empty string; Go only defaults when no args are given, so `pitain ""` hits "Unknown command: ". Scripts calling `pitain "$cmd"` with an empty variable get an error instead of `up`. Fix: treat an empty `cmd` as `"up"`. Test: `Run([]string{""})` behaves like `up`.
- [ ] **2. Config path that is a directory should default, not error** — `internal/config/config.go` `Load`. Bash's `[ -f "$CONFIG_FILE" ]` is false for a directory, so defaults were used; Go's `os.ReadFile` returns EISDIR, which isn't `ErrNotExist`, so `Load` errors and main exits 1. Fix: stat first; if the path isn't a regular file, return defaults. Test: point the config at a directory → defaults, no error.
- [ ] **3. `HOME` unset should default, not exit 1** — `cmd/pitain/main.go`. Bash used `$HOME` directly (unset → `/.config/pitain.yaml`, missing → defaults); `os.UserHomeDir()` errors when HOME is unset and main exits 1. Fix: fall back to `""` on error (bash-equivalent). Only matters in HOME-less environments.
- [ ] **4. Padded provider value should be trimmed** — `internal/config/config.go` `Load`. Bash's pipeline trimmed via `xargs`, so `provider: " ollama "` worked; Go validates the raw string and errors. Fix: `strings.TrimSpace(provider)` before validation. Test: `provider: " ollama "` → `ollama`.
- [ ] **5. `null` list item becomes the literal word `<nil>`** — `internal/config/config.go` `words`. `llamacpp_args: ["-m", null]` yields `fmt.Sprint(nil)` = `"<nil>"`, which gets passed to the llama.cpp server. (Not a fidelity break — bash's list path was broken anyway.) Fix: skip nil items. Test: `["-m", null]` → `["-m"]`.
- [ ] **6. `Real.Output` discards child stderr on success** — `internal/podman/podman.go`. `cmd.Output()` with nil Stderr throws stderr away unless the command fails; bash's `CONTAINERS=$(podman ps ...)` passed warnings through to the terminal. Effect: podman warnings during `downall`'s ps query are invisible. Fix: wire `cmd.Stderr` to `os.Stderr` and buffer stdout via `Start`/`Wait`. Note: making Stderr injectable would make this testable.
- [ ] **7. `EnsureOllamaDir` accepts a regular file as "exists"** — `internal/app/setup.go`. `os.Stat` succeeds for a file, so it prints "Directory exists" and proceeds; bash's `[ ! -d ]` → `mkdir -p` fails → exit 1. Effect: podman fails later with a mount error instead of a clear early error. Fix: check `fi.IsDir()` after stat and error otherwise. Test: models path is a file → error.

## Test gaps

- [ ] **8. `PitainDirErr` checked in 6 commands, exercised for 1** — `internal/app/app_test.go` `TestComposeRequiresPitainDir` only fails `up`. The checks exist in `deps`/`logs`/`downdeps`/`down`/`update` (verified by review) but nothing would catch a future refactor dropping one. Fix: extend the failure loop to all compose commands.
- [ ] **9. Agent `up` extras unasserted** — `internal/app/app_test.go` `TestUpPassesExtraArgs` asserts calls 0 (deps) and 2 (exec) but not call 1, where extras also reach agent `compose up` (a bash quirk worth pinning). Fix: assert call 1's args include `--foo`.

## Hygiene

- [ ] **10. Stale `// indirect` marker in `go.mod`** — `go.yaml.in/yaml/v3` is imported directly; `go mod tidy` drops the comment. No runtime effect.
- [ ] **11. Package `internal/podman` now wraps either CLI** — after `container_backend`, the package drives podman or docker. Rename to a backend-neutral name (e.g. `internal/container`) and update imports in `internal/app/app.go` and `cmd/pitain/main.go`. No behavior change; tests move with it.