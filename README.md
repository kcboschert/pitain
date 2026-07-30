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
```

## Commands

| Command | Description |
| --------- | ------------- |
| `up` | Start shared dependencies and the agent for the current directory. |
| `down` | Stop the agent for the current directory. |
| `downall` | Stop **all** running `pitain` containers globally. |
| `downdeps` | Stop only the shared dependency services. |
| `logs` | Tail the logs of the shared dependency services. |
| `exec` | Open an interactive shell or execute a command inside the agent. |
| `ps` | List all running `pitain` containers and their status. |
| `update` | Pull dependency images and rebuild the `pitain` image. |
