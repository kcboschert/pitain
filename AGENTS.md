# PROJECT KNOWLEDGE BASE

**Generated:** 2026-12-05

## OVERVIEW

Project: **pitain**
Stack: Podman, Podman Compose, mise, llama.cpp, Ollama, Debian, Bash

## STRUCTURE

* `pitain`: Main CLI script (Bash) — config parsing, provider/LLM backend selection, `podman compose` orchestration.
* `compose.deps.yaml`: Shared inference services (`llamacpp`, `ollama`), selected via compose profiles.
* `compose.agent.yaml`: Per-project agent container; joins the external `pitain-deps` network.
* `Dockerfile`: Agent image (debian:stable-slim + mise; bootstraps the container toolset at build time).
* `bin/`: In-container helper scripts — `update` (apt upgrade + `mise up`), copied into the image at `/usr/local/bin`.
* `install.sh`: Installs a `/usr/local/bin/pitain` wrapper that execs the repo's `pitain` script.
* `mise_config.toml`: Container toolset managed by mise (pi, go, node, python, dotnet, neovim, ripgrep, jq, hunk, rtk, uv, git-lfs).
* `mise.toml`: Host-side tools needed to run the CLI (`yq`).
* `TODO.md`: Planned work.
* `.pi/`, `.pi-subagents/`: Pi project config + subagent mission artifacts (untracked runtime data).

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

Inside the agent container:

| Action | Command |
| -------- | --------- |
| Update system + mise tools | `update` |

## CODING STANDARDS

* **Language**: Bash (`set -euo pipefail` in `pitain`), YAML (compose files), Dockerfile.
* **Style**: Simple, functional bash scripts, standard YAML for compose. No linter/formatter configured.

## WHERE TO LOOK

* **Source**: `./` (`pitain` is the main script; compose files define the containers)
* **Tests**: N/A (none exist)
* **Docs**: `README.md`

## NOTES

* Host requires Podman and an NVIDIA GPU: both dep services hardcode `gpus: all` / `nvidia.com/gpu=all`. The CLI itself also uses `mise` and `yq` (host tools from `mise.toml`).
* Uses a shared `pitain-deps` compose project for inference backends; the active backend is a compose profile chosen from the config file.
* `~/.config/pitain.yaml` sets the provider (`provider: llamacpp|ollama`, default `llamacpp`) and optional llama.cpp server args (`llamacpp_args`, word-split into individual server arguments). Missing `llamacpp_args` means the server runs with its default command. `llamacpp_args` is applied via a temp override compose file that writes the args as a literal YAML list (compose providers don't reliably turn interpolated strings into command lists).
* `LLAMACPP_FLAVOR` automatically selects the best `llama.cpp` image tag (`-cuda13`, `-cuda`, `-vulkan`, `-intel`, `-musa`, or none for CPU) based on host GPU/driver. Override with `LLAMA_BACKEND=cuda|rocm|vulkan|intel|musa|cpu`.
* Ollama: `pitain` auto-creates the `$OLLAMA_MODELS` host dir (default `/usr/share/ollama/.ollama/models`); container context length is 131072.
* `llamacpp` mounts the host's HF cache at `~/.cache/huggingface/hub`.
* Per-project agent naming: `pitain-<lowercased basename>-<first 8 chars of sha256 of full path>`, so projects with the same name in different directories don't collide. The workdir in the container is `/root/<basename>`.
* Agent container env: `PITAIN_PROVIDER`, `LLAMA_BASE_URL` / `LLAMA_SERVER_URL` (`http://llamacpp:8080`), `OLLAMA_API_BASE` (`http://ollama:11434`).
* Pi Session Continuity: `~/.pi` and `~/.agents` are mounted from the host to persist sessions.
* Pre-installed tools: `pi`, `mise`, `git`, plus the rest of the `mise_config.toml` toolset (bootstrapped at image build; `mise` activates via `.bashrc`).
* `pitain update` pulls the dep images and rebuilds the agent image with `--pull --no-cache`. In-container `update` runs `apt-get upgrade` + `mise up`.
* Future work is planned in `TODO.md`.
