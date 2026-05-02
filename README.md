# 🥥 coco — Cubbit Orchestrated Coding Operations

[![Build](https://github.com/cubbit/coco/actions/workflows/build.yml/badge.svg)](https://github.com/cubbit/coco/actions/workflows/build.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/cubbit/coco)](https://go.dev/doc/go1.25)
[![Go Report Card](https://goreportcard.com/badge/github.com/cubbit/coco)](https://goreportcard.com/report/github.com/cubbit/coco)
[![Docker Image](https://img.shields.io/docker/pulls/gigiozzz/coco-claude)](https://hub.docker.com/r/gigiozzz/coco-claude)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

`coco` is a Go CLI that lets you pick project folders and launch [Claude Code](https://claude.ai/code) in isolated Docker containers — one container per folder group, all managed from a persistent split-panel terminal UI.

## ✨ Features

- 🖥️ Split-panel TUI: folder selector on the left, live container sessions on the right
- 📂 Multi-select folders and launch multiple Claude Code containers simultaneously
- 🔌 Per-container PTY sessions with full VT100 emulation
- 🏷️ Marker-file system (`.coco-claude`) to control which folders are eligible for mounting
- ⚡ `--automount` flag to launch all top-level eligible folders without interaction
- 🤖 `--opencode` flag (or `o` key) to launch [opencode](https://opencode.ai) directly — no Docker required
- 🔍 `--dry-run` flag to preview the `docker` command without executing it
- ⚙️ Per-project settings file (`.coco-settings.yaml`) for image, command, and extra volume mounts

## 🚀 Quick Start

> Requirements: **Go 1.25+**, **Docker**

```bash
git clone https://github.com/cubbit/coco.git
cd coco
make build        # produces bin/coco
```

Mark folders as eligible for mounting:

```bash
touch /path/to/project/.coco-claude
```

Run:

```bash
# Use the current directory as the working directory
./bin/coco run

# Explicit working directory
./bin/coco run -d /path/to/projects

# Auto-launch all top-level eligible folders
./bin/coco run --automount

# Launch opencode directly (no Docker)
./bin/coco run --opencode

# Preview the docker command without launching
./bin/coco run --dry-run
```

## 📚 Documentation

| Document | Description |
|---|---|
| [📖 doc/usage.md](doc/usage.md) | Full CLI flags, key bindings reference |
| [⚙️ doc/configuration.md](doc/configuration.md) | Flags, settings file, environment variables |
| [🏗️ doc/architecture.md](doc/architecture.md) | Component design, message flow, rendering pipeline |
| [🐳 doc/docker.md](doc/docker.md) | Docker image, volume mounts, container naming |

## 📄 License

MIT
