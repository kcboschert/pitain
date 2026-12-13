# pitain

`pitain` is a CLI that makes it easy to run your existing [pi-coding-agent](https://pi.dev/)'s configuration across many isolated agent containers alongside a shared local inference provider.

> [!NOTE]
> Greetings, human readers. A lot of this repository was written using AI. I originally wrote a compose.yaml that mounted a project directory and my pi config into a pi container with a llama.cpp sidecar, and then I expanded it to use a shared llama.cpp container using Kimi K2.7-Code. From there, all of the work has been done using local models or the old-fashioned way.

## Features

- **Isolated Filesystems**: Each project is mounted in its own container.
- **Reuse your existing Pi Configuration**: Pitain mounts the `~/.pi` directory into the agent container.
- **Shared Local Inference Provider**: A single [llama.cpp](https://llama.app/) backend provides local inference.
- **Pi Session Continuity**: Your sessions are persisted across container restarts.
- **Container Management**: Manage pitain containers with familiar commands `up`, `exec`, `ps`, `down`
- **Pre-installed tools**: `pi`, `mise`, `git`

> [!WARNING]
> Pitain mounts the `~/.pi` directory, which contains your host machine's `auth.json`. If you have remote providers configured, they'll also be available in the container.

## Quick Start

```bash
go install github.com/kcboschert/pitain/cmd/pitain@latest
cd /my/project
pitain
```

### Prerequisites

- [Podman](https://podman.io/) or [Docker](https://www.docker.com/) (set `container_backend: docker` to use Docker)
- [Go](https://go.dev/) (to build pitain from source)

### Installation

`pitain` is a Go binary. Install it from GitHub with `go install`:

```bash
go install github.com/kcboschert/pitain/cmd/pitain@latest
```

This places the binary in `$(go env GOBIN)` or `$(go env GOPATH)/bin`. The binary is self-contained: the first compose command extracts its runtime files (compose files, Dockerfile) to `~/.cache/pitain`.

To develop against a checkout, clone the repo and run `make install` (which runs `go install ./cmd/pitain`). Then set `PITAIN_DIR` to the repo directory so pitain uses the checkout's runtime files instead of the extracted ones.

### Basic Usage

```bash
cd /path/to/my_project
# start agent + dependency container(s) if they're not running,
# and start a terminal inside the agent container
pitain

# see the container statuses
pitain ps

# stop the dependencies
pitain downdeps
# start the dependencies
pitain deps
# tail the dependencies' logs
pitain logs

# stop the agent container
pitain down
# start the agent. also starts any dependencies that are not running
pitain up
# run a command in the agent container
pitain exec ls -la

# see the full list of commands
pitain help
```

### Configuration

`pitain` reads `~/.config/pitain.yaml` (optional):

```yaml
# which shared inference provider to run (llamacpp or ollama)
provider: llamacpp
# which container CLI to drive (podman or docker). Default: podman
container_backend: podman
# INI presets file for the llama.cpp server (optional). Empty = the image's
# default command (no arguments). When set, pitain mounts it into the
# container and starts llama-server in router mode via --models-preset.
# Accepts an absolute path or one starting with ~.
llamacpp_presets_file: ~/presets.ini
# Environment variables for the agent container (optional). Passed through
# to compose verbatim, exactly like docker compose's `environment` attribute:
# list or map form, bare names (forwarded from your shell), and ${VAR}
# interpolation all work — compose resolves them at run time.
environment:
  - DEBUG
  - API_KEY=${API_KEY}
# Extra bind mounts for the agent container (optional). Passed through to
# compose verbatim, exactly like compose's `volumes` attribute — pitain
# never interprets them; compose resolves ~ and ${VAR} at run time.
pi_volumes:
  - ~/.gitconfig:/root/.gitconfig:ro
# Extra bind mounts for the active provider container (llamacpp or ollama)
# (optional), with the same verbatim pass-through rules.
provider_volumes:
  - /data/models:/models:ro
```

With a presets file, llama-server runs in **router mode**: each `[section]` in the INI file defines a model and its parameters, and requests are routed by the `"model"` field. Set your pi config's model to one of the preset section names. See the [llama.cpp preset docs](https://github.com/ggml-org/llama.cpp/blob/master/docs/preset.md) for the file format.
