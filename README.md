# md-viewer

A lightweight CLI tool that previews Markdown files in a native webview window with GitHub Flavored Markdown rendering.

## Features

- GitHub Flavored Markdown (tables, task lists, strikethrough, autolinks)
- Native webview window (GTK/WebKit on Linux)
- **Tabbed interface** — open multiple files in one window: pass several files at once, or invoke repeatedly
- **Live reload** — every open file is watched and re-rendered automatically on save (macOS and Linux), including editors that save via temp file + rename (vim, JetBrains, TextEdit, …)
- **Dark / Light theme** — dark by default, toggle with toolbar button or `Ctrl+Shift+L`
- **Zoom** — 180% default, adjust with `Ctrl+` / `Ctrl-` / `Ctrl+0`
- **Git diff view** — `±` toolbar button or `Ctrl+Shift+D` toggles a GitHub-style diff of the active tab (working tree vs. last commit) with line numbers, colored add/remove rows and +N/−M stats
- **Print** — toolbar button or `Ctrl+P` / `Cmd+P` (macOS) prints only the active tab
- **In-tab search** — press `/`, `Ctrl+F` or `Cmd+F` (macOS) to search, `Enter`/`F3` (with `Shift` to go back) to navigate matches
- **Quick index** — press `Ctrl+Shift+A` for a live index of all tabs & headings; type to filter, `Enter`/click to jump
- **Tab management** — switch tabs with `Ctrl+Tab`/`Ctrl+PgDown`, close with `Ctrl+W` or middle-click; drag tabs to reorder, right-click a tab for move/pin/close options (pinned tabs stay compact at the far left, Chrome-style)
- **Help dialog** — click the `?` toolbar button or press `Ctrl+?` to list all shortcuts
- **Reload** — right-click → Reload (or Reload in a tab's context menu) re-renders all open tabs from disk, keeping the active tab, zoom and scroll position
- Background process — CLI returns immediately, process exits when window closes

## Requirements

- Go 1.22+
- Linux: `libgtk-3-dev` and `libwebkit2gtk-4.1-dev`

```bash
sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev
```

## Install (Homebrew, macOS and Linux)

```bash
brew install vukasin-nikodijevic/tap/md-viewer
```

Installs the prebuilt release binary. On Linux it uses the system GTK/WebKitGTK: `sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0`.

## Prebuilt binaries

Each `v*` tag publishes a [GitHub release](https://github.com/vukasin-nikodijevic/markdown-viewer/releases) with builds for macOS (arm64, amd64) and Linux (amd64, arm64):

```bash
tar -xzf md-viewer_<version>_<os>_<arch>.tar.gz
sudo install -m755 md-viewer_<version>_<os>_<arch>/md-viewer /usr/local/bin/
```

- Linux needs the runtime libraries: `sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0`
- macOS: the binary isn't notarized; if it was downloaded with a browser, clear the quarantine flag with `xattr -d com.apple.quarantine md-viewer`

## Build & Install

```bash
make
sudo make install        # installs to /usr/local/bin
# or
PREFIX=~/.local make install  # user-local install
```

## Usage

```bash
# Open a file (starts viewer in background)
md-viewer README.md

# Open several files at once — each becomes its own tab
md-viewer README.md AGENTS.md go.mod

# Open another file as a new tab in the existing viewer
md-viewer Makefile
```

## Keyboard Shortcuts

| Shortcut           | Action             |
| ------------------ | ------------------ |
| `Ctrl+=`           | Zoom in            |
| `Ctrl+-`           | Zoom out           |
| `Ctrl+0`           | Reset zoom         |
| `Ctrl+Shift+D`     | Toggle Git diff view (active tab) |
| `Ctrl+Shift+L`     | Toggle theme       |
| `Ctrl+P` / `Cmd+P` | Print active tab (`Cmd+P` on macOS) |
| `Ctrl+?`           | Show keyboard shortcuts help |
| `/`                | Open search        |
| `Ctrl+F` / `Cmd+F` | Open search (`Cmd+F` on macOS) |
| `Ctrl+Shift+A`     | Quick index (all tabs & headings) |
| `Esc`              | Close search / index / help |
| `Enter` / `F3`     | Next match         |
| `Shift+Enter` / `Shift+F3` | Previous match |
| `Ctrl+Tab`         | Next tab           |
| `Ctrl+PgDown`      | Next tab           |
| `Ctrl+Shift+Tab`   | Previous tab       |
| `Ctrl+PgUp`        | Previous tab       |
| `Ctrl+O` / `Cmd+O` | Open file in new tab (`Cmd+O` on macOS) |
| `Ctrl+W`           | Close tab          |
| Middle-click tab   | Close tab          |
| Drag tab           | Reorder tabs       |
| Right-click tab    | Move / pin / close / reload options |
