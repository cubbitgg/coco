# Architecture

## Overview

coco is a bubbletea TUI application that manages multiple Docker container sessions simultaneously. The terminal is owned by coco for the full lifetime of the process; containers are attached via PTY subprocesses rather than `syscall.Exec`.

## Package Layout

```
main.go
cmd/
  root.go      cobra root; default sub-command is run
  run.go       flags, loads settings, resolves defaults, calls tui.RunApp()
  version.go   version/commit/go baked in via -ldflags
internal/
  docker/
    runner.go   Config, BuildArgs(), DryRunCommand(), folderTarget()
    settings.go LoadSettings(), Settings (YAML), ApplyDefaults()
  tui/
    app.go      AppModel — top-level bubbletea model, layout, RunApp()
    sidebar.go  SidebarModel — left panel (folder selector + container rows)
    tree.go     TreeModel — recursive directory tree, expand/collapse, multi-select
    session.go  SessionModel — PTY lifecycle, VT100 emulator, I/O per container
    messages.go bubbletea Msg types
    styles.go   all lipgloss style vars, sidebarWidth = 32
```

## Layout

```
┌──────────────────────────────────────────────────────────────┐
│ Sidebar (32 cols)  │ Main panel (remaining width)            │
│────────────────────│                                         │
│ > Folder Selector  │  [tree view / session output / dry-run] │
│   agent-sandbox-.. │                                         │
│   agent-sandbox-.. │                                         │
└──────────────────────────────────────────────────────────────┘
```

Composed with `lipgloss.JoinHorizontal(lipgloss.Top, sidebar, main)`.  
Sidebar has a right-border-only style (`lipgloss.NormalBorder()` on the right side).

## AppModel

`AppModel` is the root bubbletea model. **All three bubbletea methods use pointer receivers** so that `m.program = p` can be set before `p.Run()` starts — this allows PTY goroutines to call `program.Send()` safely.

```go
type AppModel struct {
    width, height    int
    sidebar          SidebarModel
    tree             TreeModel
    sessions         []*SessionModel
    activeSidebarIdx int    // 0 = folder selector, 1..N = containers
    inputMode        bool
    showHelp         bool
    dockerImage      string
    containerCommand string
    autoMount        bool
    dryRun           bool
    dryRunOutput     string
    program          *tea.Program
}
```

### Input Routing

```
Key event received
│
├── inputMode == true
│   ├── Ctrl+P  → set inputMode = false
│   └── anything else → WriteInput(keyMsgToBytes(msg)) to active session pty
│
├── activeSidebarIdx == 0 (folder selector)
│   └── delegate to TreeModel.Update
│
└── navigation keys
    ├── Tab / Shift+Tab → cycle activeSidebarIdx, clear inputMode
    ├── q / Ctrl+C      → cleanup + tea.Quit
    ├── ?               → toggle help overlay
    ├── Esc             → close help overlay
    └── i / Enter       → set inputMode = true (session panels only)
```

### Message Flow

```
PTY goroutine ──────────────────────────────────────────────────────────────┐
  ptmx.Read() → program.Send(ContainerOutputMsg{ID, Data})                  │
  cmd.Wait()  → program.Send(ContainerExitedMsg{ID, ExitCode})              │
                                                                             │
bubbletea event loop                                                         │
  ContainerOutputMsg → sessions[id].HandleOutput(data)  ◄────────────────── ┘
  ContainerExitedMsg → sessions[id].status = "exited(N)"
                     → sidebar.UpdateStatus(id, status)
  LaunchContainersMsg → newSession(id, cfg, program)
                      → sidebar.AddContainer(name)
  tea.WindowSizeMsg  → propagate width/height to sidebar, tree, all sessions
```

## TreeModel

`TreeModel` renders a recursive directory tree with expand/collapse and multi-select.

### Eligibility Rules

| Condition | Result |
|---|---|
| Non-root folder has `.coco-claude` | Folder and **all descendants** are eligible |
| Root folder has `.coco-claude` | Files inside root are eligible; direct subdirs are **not** made eligible by root's marker |
| Folder has no marker and no eligible ancestor | Folder is ineligible (`[✗]`) |

Hidden directories (`.name`) are shown at root level only when the root itself has a `.coco-claude` marker.

Files are shown only at root level (never inside subdirectories).

### Top-Level Eligible Rule

A node is **top-level eligible** (`topLevel == true`) when `eligible == true` and the parent node is not eligible. This is set statically in `buildTree`.

| Indicator | Meaning |
|---|---|
| `[ ]` green | Eligible and top-level — selectable with Space |
| `[·]` yellow | Eligible but covered by an eligible ancestor — not independently launched |
| `[✓]` green | Selected |
| `[✗]` grey | Not eligible |

`a` key and `--automount` collect only top-level eligible folders via `collectTopLevelEligible()`.  
Manual `Enter` calls `deduplicateByAncestry()` on the selected set so a covered child is dropped when its parent is also selected.

### Flat List

`rebuildFlat()` performs a DFS walk of expanded nodes and stores visible nodes in `m.flat`. All cursor and scroll operations work against this slice.

## Configuration Resolution

Flag defaults for `--docker-image` and `--command` are resolved in `cmd/run.go` `init()`:

```
os.Getwd() → LoadSettings() → Settings.ApplyDefaults() → StringVar default
                                                               ↓
                                                    cobra flag parsing
                                                               ↓
                                                   tui.RunApp(resolved values)
```

`ApplyDefaults()` fills any empty `Settings` field with the hard-coded default, so by the time `StringVar` is called the value is always non-empty and cobra's normal override mechanism handles CLI flags.

## SessionModel

Each running container is represented by a `SessionModel`.

### PTY + VT100 Pipeline

```
docker run (pty subprocess)
  │  raw bytes
  ▼
ptmx.Read() goroutine
  │  ContainerOutputMsg
  ▼
SessionModel.HandleOutput()
  │  term.Write(data)
  ▼
vt10x.Terminal (VT100 emulator)
  │  renderVT() reads cell buffer
  ▼
ANSI string → lipgloss layout → bubbletea View()
```

`renderVT()` reads the screen buffer cell-by-cell, emitting delta ANSI codes (tracks foreground, background, and attribute changes; resets at end of each line).

### PTY Sizing

`Resize(rows, cols)` subtracts 2 rows for the status bar and help bar before passing dimensions to both `pty.Setsize` and `vt10x.Terminal.Resize`. Note: vt10x takes **cols first, rows second** — opposite of most APIs.

### Container Naming

Container names are derived from the set of selected folders:

```
SHA256(sort(folders).join("\x00"))  →  first 4 bytes as hex  →  agent-sandbox-XXXXXXXX
```

The same folder selection always produces the same name. The name is used both as the TUI label and as the Docker `--name` / `--hostname` argument.

## Key Dependencies

| Package | Version | Purpose |
|---|---|---|
| `charmbracelet/bubbletea` | v1.3.10 | TUI event loop |
| `charmbracelet/lipgloss` | v1.1.0 | Layout and styling |
| `creack/pty` | v1.1.24 | PTY subprocess management |
| `hinshun/vt10x` | 5011da42 | VT100 terminal emulator |
| `spf13/cobra` | v1.10.2 | CLI framework |
| `gopkg.in/yaml.v3` | v3.0.1 | Settings file parsing |

The `hinshun/vt10x` fork is used (not `vt10x/vt10x`) because the canonical module path is inaccessible via the Go module proxy.

Mouse capture is intentionally disabled so terminal-native text selection and copy/paste work normally.
