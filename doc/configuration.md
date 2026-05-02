# Configuration

## CLI Flags

All flags belong to the `run` sub-command (also the default command when none is specified).

| Flag | Short | Default | Description |
|---|---|---|---|
| `--directory` | `-d` | cwd | Working directory — the root of the folder tree shown in the TUI |
| `--docker-image` | | `gigiozzz/coco-claude:latest` | Docker image to launch for each container session |
| `--command` | | `claude` | Command to run inside the container |
| `--automount` | | `false` | Auto-select and launch all top-level eligible folders without manual selection |
| `--opencode` | | `false` | Launch `opencode` directly in the working directory (no Docker, no folder selector) |
| `--dry-run` | | `false` | Print the full `docker run` command (or opencode invocation) in the TUI instead of executing it |

Defaults for `--docker-image` and `--command` can be overridden by the settings file (see below). The resolution order is:

```
CLI flag  >  .coco-settings.yaml  >  hard-coded default
```

### Examples

```bash
# Use current directory, default image
coco run

# Explicit project root
coco run -d ~/projects

# Custom image
coco run --docker-image myorg/my-claude:v2

# Custom container command
coco run --command zsh

# Auto-launch all eligible folders
coco run --automount

# Preview what would be executed
coco run --dry-run

# Launch opencode directly (no Docker)
coco run --opencode

# Preview opencode invocation without launching
coco run --opencode --dry-run
```

## Settings File

coco optionally reads a YAML settings file. Two locations are checked in order; the first file found wins:

1. `<workDir>/.coco-settings.yaml`
2. `$HOME/.coco/.coco-settings.yaml`

### Schema

```yaml
docker-image: myorg/coco-claude:v2       # optional; overrides default image
command: zsh                              # optional; overrides default container command
extra-folders:
  - hostFolderPath: /absolute/host/path
    targetFolderPath: /absolute/container/path
  - hostFolderPath: /another/host/path
    targetFolderPath: /workspace/custom
```

All fields are optional. Any field left absent (or the file absent entirely) falls back to the hard-coded default.

### `docker-image` and `command`

These set the per-project defaults used when the corresponding CLI flag is not explicitly passed. CLI flags always win:

| Source | `docker-image` wins? |
|---|---|
| CLI flag passed | Yes — always |
| Settings file only | Yes — overrides hard-coded default |
| Neither | Hard-coded default: `gigiozzz/coco-claude:latest` / `claude` |

> **Note:** The settings file is loaded at startup using the current working directory (`os.Getwd()`). If `--directory` points elsewhere its settings file still controls volume mounts (via `extra-folders`) but the image/command defaults come from the cwd settings.

### `extra-folders`

Controls the additional volume mounts (credentials, shared tooling, etc.) beyond the selected project folders.

| `extra-folders` | Mounts applied |
|---|---|
| Empty / absent | Standard mounts (see below) |
| One or more entries | **Only** the listed mounts; standard mounts are skipped |

The selected project folders are always mounted regardless of this setting.

### Standard Mounts (default when no `extra-folders`)

| Host path | Container path | Purpose |
|---|---|---|
| `~/.claude` | `/home/agent/.claude` | Claude credentials and config |
| `~/.config/claude` | `/home/agent/.config/claude` | Additional Claude config (if present) |

Both paths are checked with `os.Stat`; a mount is skipped if the host directory does not exist.

## Eligible Folder Marker

A directory is eligible for selection (shown in green with `[ ]`) only when it contains a `.coco-claude` marker file:

```bash
touch /path/to/project/.coco-claude
```

### Eligibility Cascade

| Marker location | Eligible nodes |
|---|---|
| Non-root folder | Folder itself + all descendants |
| Root folder (`workDir`) | Files directly inside root only |

Root's marker never propagates eligibility to its subdirectories — each subdirectory must carry its own marker (or inherit from a non-root ancestor that does).

### Top-Level Eligible Rule

A node is **top-level eligible** when it is eligible and its parent is not eligible. Covered nodes (eligible but parent is also eligible) display `[·]` in yellow.

- `a` key and `--automount` launch only top-level eligible folders.
- Manual `Enter` launch deduplicates by ancestry: if both a parent and child are selected, the child is dropped.

## opencode Mode

`--opencode` bypasses Docker entirely and launches the `opencode` command as a local PTY subprocess in the working directory. No `.coco-claude` marker files are needed — the entire `workDir` is the workspace.

- The `o` key in the folder selector does the same thing interactively.
- `--opencode` has no settings-file equivalent; it is a CLI-only flag.
- `--opencode` and `--automount` are independent: `--opencode` takes priority when both are set.

## Environment Variables

coco itself reads no environment variables at startup. The container inherits the host environment passed via `docker run -e`:

| Variable | Value | Purpose |
|---|---|---|
| `TERM` | `xterm-256color` | Correct terminal capability negotiation inside the container |

## Version Information

Version, commit SHA, and Go version are baked in at build time via `-ldflags`:

```bash
make build   # injects git describe, git rev-parse HEAD, go version
```

Without `make`, all three read as `dev` / `none` / `unknown`.

```bash
coco version
# coco v0.1.0 (commit: abc1234, go: go1.21.5)
```
