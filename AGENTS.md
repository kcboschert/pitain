# PROJECT KNOWLEDGE BASE

**Generated:** 2026-12-12

## OVERVIEW

Project: **pitain**
Stack: Podman, Podman Compose, mise, llama.cpp, Ollama, Debian, Go

## STRUCTURE

* `cmd/pitain/main.go`: CLI entrypoint — thin wiring of config, GPU flavor probe, and the assets provider.
* `embed.go`: embeds the runtime files (compose files, Dockerfile, `image/`) into the binary via `go:embed`.
* `internal/`: CLI packages — `config` (YAML config), `flavor` (llama.cpp image tag detection), `podman` (runner + compose helpers), `app` (command dispatch + per-project container naming), `assets` (extracts the embedded runtime files to the cache dir).
* `pitain` (built binary, git-ignored): the compiled CLI, produced by `make build`.
* `compose.deps.yaml`: Shared inference services (`llamacpp`, `ollama`), selected via compose profiles.
* `compose.agent.yaml`: Per-project agent container; joins the external `pitain-deps` network.
* `Dockerfile`: Agent image (debian:stable-slim + mise; bootstraps the container toolset at build time).
* `Makefile`: `build`, `test`, `install` targets (`install` = `go install ./cmd/pitain`).
* `image/`: Files intended for the podman image, COPYed by the Dockerfile.
* `image/mise_config.toml`: Container toolset managed by mise (pi, go, node, python, dotnet, neovim, ripgrep, jq, hunk, rtk, uv, git-lfs).
* `mise.toml`: Host-side tools needed to build the CLI (`go`).
* `TODO.md`: Planned work.
* `AGENT_TODO.md`: Deferred review findings from the Go rewrite (minor behavioral divergences, test gaps, hygiene).

## COMMANDS

| Action | Command |
| -------- | --------- |
| Run (default: deps + agent + shell) | `pitain` / `pitain up` |
| Update (pull deps + rebuild agent image) | `pitain update` |
| PS | `pitain ps` |
| Exec | `pitain exec [cmd]` |
| Logs (deps) | `pitain logs` |
| Deps (start deps only) | `pitain deps` |
| Down (stop agent) | `pitain down` |
| DownAll (stop all pi-tainers) | `pitain downall` |
| Downdeps (stop deps) | `pitain downdeps` |
| Help | `pitain help` |
| Build | `make build` |
| Test | `make test` |
| Install | `make install` |
| Run llamacpp container | `make llamacpp` |

## CODING STANDARDS

* **Language**: Go (CLI), YAML (compose files), Dockerfile.
* **Style**: TDD — every package under `internal/` has tests; run `go test ./...` (or `make test`). Simple, readable code over clever.

## WHERE TO LOOK

* **Source**: `cmd/pitain/` (entrypoint), `internal/*` (logic); compose files define the containers
* **Tests**: `go test ./...` (`make test`)
* **Docs**: `README.md`

## NOTES

* Host requires Podman and an NVIDIA GPU: both dep services hardcode `gpus: all` / `nvidia.com/gpu=all`. The llama.cpp server binds to `127.0.0.1:8080` only (loopback). The CLI needs Go only to build; at runtime it needs nothing but Podman (no `mise`/`yq` anymore).
* The binary is self-contained: `embed.go` embeds the compose files, Dockerfile, and `image/`; `internal/assets` extracts them to `~/.cache/pitain` (or `$XDG_CACHE_HOME/pitain`) behind a content-hash stamp, lazily and only for compose commands. `help`, `ps`, `downall`, and `exec` never touch disk. `PITAIN_DIR` env var overrides the cache dir (dev against a checkout). Deleting `~/.cache/pitain` resets it.
* Install: `make install` runs `go install ./cmd/pitain`; the binary lands in `GOBIN`/`GOPATH/bin` (default `~/go/bin`), which must be on PATH.
* Uses a shared `pitain-deps` compose project for inference backends; the active backend is a compose profile chosen from the config file.
* `~/.config/pitain.yaml` sets the provider (`provider: llamacpp|ollama`, default `llamacpp`) and optional llama.cpp presets file (`llamacpp_presets_file`, a path to an INI presets file for router mode). When set, pitain mounts the file read-only into the container and starts llama-server with `--models-preset`. The path must be absolute or start with `~`. Missing presets file means the server runs with its default command. The presets override is applied via a temp compose file written by `internal/podman.WritePresetOverride`. The `environment` key (list or map, exactly like docker compose's `environment` attribute) is passed through verbatim into the agent container via a temp compose override written by `internal/podman.WriteEnvironmentOverride`; pitain never interprets it — compose resolves bare names and `${VAR}` interpolation at run time. The `pi_volumes` and `provider_volumes` keys are lists of compose volume strings passed verbatim into the agent container and the active provider container via a temp compose override written by `internal/podman.WriteVolumeOverride`; pitain never interprets them.
* `LLAMACPP_FLAVOR` automatically selects the best `llama.cpp` image tag (`-cuda13`, `-cuda`, `-vulkan`, `-intel`, `-musa`, or none for CPU) based on host GPU/driver. Override with `LLAMA_BACKEND=cuda|rocm|vulkan|intel|musa|cpu`.
* Ollama: `pitain` auto-creates the `$OLLAMA_MODELS` host dir (default `/usr/share/ollama/.ollama/models`); container context length is 131072.
* `llamacpp` mounts the host's HF cache at `~/.cache/huggingface/hub`.
* Per-project agent naming: `pitain-<lowercased basename>-<first 8 chars of sha256 of full path>`, so projects with the same name in different directories don't collide. The workdir in the container is `/root/<basename>`.
* Agent container env: `PITAIN_PROVIDER`, `LLAMA_BASE_URL` / `LLAMA_SERVER_URL` (`http://llamacpp:8080`), `OLLAMA_API_BASE` (`http://ollama:11434`).
* Pi Session Continuity: `~/.pi` and `~/.agents` are mounted from the host to persist sessions.
* Pre-installed tools: `pi`, `mise`, `git`, plus the rest of the `image/mise_config.toml` toolset (bootstrapped at image build; `mise` activates via `.bashrc`).
* `pitain update` pulls the dep images and rebuilds the agent image with `--pull --no-cache`.
* MIT licensed (see `LICENSE`).
* Future work is planned in `TODO.md`; deferred review findings in `AGENT_TODO.md`.
