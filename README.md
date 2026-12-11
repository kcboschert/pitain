# pitain

`pitain` is a CLI that makes it easy to run your existing [pi-coding-agent](https://pi.dev/)'s configuration across many isolated agent containers alongside a shared local inference provider.

> [!NOTE]
> Greetings, human readers. A lot of this repository was written using AI. I originally wrote a compose.yaml that mounted a project directory and my pi config into a pi container with a llama.cpp sidecar, and then I expanded it to use a shared llama.cpp container using Kimi K2.7-Code. From there, all of the work has been done using local models of <= 12B parameters or the old-fashioned way.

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
git clone https://github.com/kcboschert/pitain.git ~/pitain && cd ~/pitain && ./install.sh
cd /my/project
pitain
```

### Prerequisites

- [Podman](https://podman.io/)

### Installation

To install `pitain`:

```bash
git clone https://github.com/kcboschert/pitain.git ~/pitain
cd ~/pitain
./install.sh
```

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
# args passed to the llama.cpp server (optional; empty = server's default command)
# word-split into individual server arguments
llamacpp_args: "--gpu-layers 99 --flash-attn on --threads 18"
```
