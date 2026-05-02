# Docker

## Default Image

The default Docker image is `gigiozzz/coco-claude:latest`, built from the `Dockerfile` in the repo root. This default can be overridden per-project in `.coco-settings.yaml` or at runtime with `--docker-image`.

### Build & Publish

```bash
make docker-build   # docker build -t gigiozzz/coco-claude:latest .
make docker-push    # docker push gigiozzz/coco-claude:latest
```

### Image Contents

Base: `debian:bookworm-slim`

| Component | Details |
|---|---|
| Shell | `zsh` with oh-my-zsh, `git` plugin, autosuggestions, syntax highlighting |
| Tools | `git`, `jq`, `vim`, `curl`, `wget`, `less`, `sudo` |
| User | `agent` (UID/GID 1000, non-root) |
| Workdir | `/workspace` |
| Claude Code | Binary copied to `/usr/local/bin/claude` |

Claude Code is installed to `/usr/local/bin/claude` (outside the `~/.claude` bind-mount path) so that mounting the host's `~/.claude` at runtime cannot shadow the binary.

### Build Arguments

| ARG | Default | Description |
|---|---|---|
| `TZ` | `Europe/Rome` | Container timezone |
| `USER_NAME` | `agent` | Non-root username |
| `USER_UID` | `1000` | User ID |
| `USER_GID` | `1000` | Group ID |

## Container Lifecycle

Each time you press `Enter` on a non-empty folder selection (or use `a` / `--automount`) coco creates one container session for the selected set of folders:

```
newSession(id, cfg, program)
  ├── cfg.Name = containerName(cfg.Folders)   // deterministic hash
  ├── docker.BuildArgs(cfg)                   // assemble docker run args
  ├── pty.Start(exec.Command("docker", args)) // start subprocess with PTY
  ├── goroutine: read PTY → ContainerOutputMsg
  └── goroutine exit: cmd.Wait() → ContainerExitedMsg
```

Containers run with `--rm` so they are automatically removed when they exit.

## Container Naming

Container names are deterministic and derived from the selected folders:

```
name = "agent-sandbox-" + hex(SHA256(sort(folders).join("\x00"))[:4])
```

- The folder list is **sorted** before hashing so selection order does not matter.
- The same folder selection always produces the same 8-character hex suffix.
- The name is passed as both `--name` (container name) and `--hostname` to Docker.
- The same name appears in the TUI sidebar.

Example: `agent-sandbox-3f8a1c22`

## Container Command

The command run inside the container defaults to `claude`. It can be changed via:

- `.coco-settings.yaml`: `command: zsh`
- CLI flag: `--command bash`

CLI flag takes priority over the settings file. See [configuration.md](configuration.md) for the full resolution order.

## Volume Mounts

### Selected Project Folders

Each selected folder is mounted preserving its path relative to the working directory:

```
host: <workDir>/pippo/pluto   →   container: /workspace/pippo/pluto
host: <workDir>/foo           →   container: /workspace/foo
```

If the selected folder is outside `workDir`, only the base name is used:

```
host: /other/path/bar         →   container: /workspace/bar
```

### Credential / Config Mounts (standard)

When no `extra-folders` settings file is present:

| Host | Container |
|---|---|
| `~/.claude` | `/home/agent/.claude` |
| `~/.config/claude` | `/home/agent/.config/claude` |

Each mount is conditional — skipped if the host directory does not exist.

### Custom Extra Folders

See [configuration.md — Settings File](configuration.md#settings-file) for how to override standard mounts with a `.coco-settings.yaml` file.

## Full docker run Command

A representative command for one selected folder with standard mounts:

```bash
docker run --rm -it \
  --name agent-sandbox-3f8a1c22 \
  --hostname agent-sandbox-3f8a1c22 \
  -e TERM=xterm-256color \
  -v ~/.claude:/home/agent/.claude \
  -v ~/.config/claude:/home/agent/.config/claude \
  -v /projects/myapp:/workspace/myapp \
  -w /workspace \
  gigiozzz/coco-claude:latest \
  claude
```

Use `coco run --dry-run` to preview the exact command that would be executed for your current selection.
