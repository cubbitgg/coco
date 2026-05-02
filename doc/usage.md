# Usage

## Command Reference

```
coco run [flags]

Flags:
  -d, --directory string       Working directory (default: cwd)
      --docker-image string    Docker image to use (default: gigiozzz/coco-claude:latest)
      --command string         Command to run inside the container (default: claude)
      --automount              Auto-select and launch all top-level eligible folders
      --opencode               Launch opencode directly in the working directory (no Docker)
      --dry-run                Print the docker command (or opencode invocation) without executing it
```

Defaults for `--docker-image` and `--command` can be set per-project in `.coco-settings.yaml` — CLI flags always take priority. See [configuration.md](configuration.md).

## Key Bindings

| Key | Context | Action |
|---|---|---|
| `Tab` / `Shift+Tab` | Global | Cycle sidebar rows |
| `q` / `Ctrl+C` | Not input mode | Quit |
| `?` | Not input mode | Toggle help overlay |
| `Esc` | Help overlay open | Close overlay |
| `↑/↓` or `k/j` | Folder selector | Move cursor |
| `→/←` or `l/h` | Folder selector | Expand / collapse |
| `Space` | Folder selector | Toggle folder selection |
| `a` | Folder selector | Launch all top-level eligible folders |
| `o` | Folder selector | Launch opencode directly in working directory |
| `Enter` | Folder selector | Launch containers |
| `Esc` | Folder selector | Clear all selections |
| `i` / `Enter` | Session panel | Enter input mode |
| `Ctrl+P` | Session panel, input mode | Exit input mode |
