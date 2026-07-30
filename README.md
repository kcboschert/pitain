# pipod

`pipod` is a CLI tool that makes it easy to run your existing [pi-coding-agent](https://pi.dev/)'s configuration across many isolated agent containers alongside a shared local inference provider.

> [!NOTE]
> Greetings, human readers. A lot of this repository was written using AI. I originally wrote a compose.yaml that mounted a project directory and my pi config into a pi container with a llama.cpp sidecar, and then I expanded it to use a shared llama.cpp container using Kimi K2.7-Code. From there, all of the work has been done using local models of <= 12B parameters or the old-fashioned way.

## Features

- **Isolated Filesystems**: Each project is mounted in its own container.
- **Reuse your existing Pi Configuration**: Pipod mounts the `~/.pi` directory into the agent container.
- **Shared Local Inference Provider**: A single [llama.cpp](https://llama.app/) backend provides local inference.
- **Pi Session Continuity**: Your sessions are persisted across container restarts.
- **Container Management**: Manage pipod containers with familiar commands `up`, `exec`, `ps`, `down`
- **Pre-installed tools**: `pi`, `mise`, `git`

> [!WARNING]
> Pipod mounts the `~/.pi` directory, which contains your host machine's `auth.json`. If you have remote providers configured, they'll also be available in the container.

## Quick Start

### Prerequisites

- [Podman](https://podman.io/)

### Installation

To install `pipod`:

```bash
git clone https://github.com/kcboschert/pipod.git ~/pipod
cd ~/pipod
./install.sh
```

### Basic Usage

```bash
cd /path/to/my_project
# start agent + dependency container(s) if they're not running,
# and start a terminal inside the agent container
pipod

# see the container statuses
pipod ps

# stop the dependencies
pipod downdeps
# start the dependencies
pipod deps
# tail the dependencies' logs
pipod logs

# stop the agent container
pipod down
# start the agent. also starts any dependencies that are not running
pipod up
# run a command in the agent container
pipod exec ls -la
```

## Commands

| Command | Description |
| --------- | ------------- |
| `up` | Start shared dependencies and the agent for the current directory. |
| `down` | Stop the agent for the current directory. |
| `downall` | Stop **all** running `pipod` containers globally. |
| `downdeps` | Stop only the shared dependency services. |
| `logs` | Tail the logs of the shared dependency services. |
| `exec` | Open an interactive shell or execute a command inside the agent. |
| `ps` | List all running `pipod` containers and their status. |
| `update` | Pull dependency images and rebuild the `pipod` image. |
