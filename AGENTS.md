# AGENTS.md

## Project Overview

`md-viewer` — A Go CLI tool that renders Markdown files in a native webview window using GitHub Flavored Markdown styling.

## Tech Stack

- **Language:** Go 1.22+
- **Markdown parser:** github.com/yuin/goldmark with GFM extension
- **File watching:** github.com/fsnotify/fsnotify v1.7.0 (live reload on save)
- **Webview:** github.com/webview/webview_go (CGO, requires gtk3 + webkit2gtk-4.0); vendored under `third_party/webview_go` with a `replace` in go.mod — see Constraints
- **OS support:** Linux (webkit2gtk), macOS (WebKit), Windows (WebView2)

## Build Requirements (Linux)

```bash
sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev
make
```

- `webview_go` requires `webkit2gtk-4.0` via pkg-config; `.pkg-config/webkit2gtk-4.0.pc` shims it to 4.1.
- The `Makefile` sets `PKG_CONFIG_PATH` automatically.

## Architecture

- `main.go` — CLI, IPC (Unix socket), loopback page server, webview
- `watch.go` — `fileWatcher`: live-reload file watching (tests in `watch_test.go`)
- `diff.go` — `gitDiff`: per-file unified diff for the diff view (tests in `diff_test.go`)
- `print_darwin.go` / `print_other.go` — `nativePrint`: macOS-only NSPrintOperation bridge (no-op elsewhere)
- `template.html` — embedded via `go:embed`; tab UI, GitHub markdown CSS, diff view, print CSS, zoom/theme JS
- **Single-process tabs:** First invocation starts the viewer; subsequent invocations send file paths via Unix socket (`$XDG_RUNTIME_DIR/md-viewer-UID.sock`). Each file opens as a tab.
- **Detach pattern:** Parent process launches child with `MD_VIEWER_DETACHED=1` env var and `Setsid: true`, then exits. Child opens webview and runs until window closed.
- **Live reload:** `fileWatcher` (fsnotify: inotify on Linux, kqueue on macOS) watches each open file's *parent directory* and filters events to open files — a per-file watch is lost when an editor saves atomically (temp file + rename, or backup rename). Watches are ref-counted per tab and dropped when the last tab for a file/dir closes. Write/Create events are debounced (100 ms), then the file is re-rendered and pushed via `updateTabContent()`; an open search is re-applied.
- **Page serving:** The page is served from a loopback HTTP server (`127.0.0.1:<random port>/<random token>/`, Host header checked) and loaded with `w.Navigate()`, not `SetHtml()` — a page loaded from an HTML string has no URL, so right-click → Reload produced a blank page on macOS. Go keeps the ordered list of open tabs (JS reports closes via the `tabClosed` binding); every page load re-renders them from disk. Active tab, zoom and scroll are saved to `sessionStorage` on `beforeunload` and restored after `initTabs()`.
- **Rendering pipeline:** Read .md file → goldmark GFM → HTML string → injected into the page via `initTabs()` on load, or JS `addTab()` for tabs opened later
- **Theme/Zoom:** Dark theme default, 180% default zoom. CSS custom properties for theming. `localStorage` wrapped in try/catch (data URI origin restriction).
- **In-tab search:** `/`, `Ctrl+F` or `Cmd+F` opens search bar, `Esc` closes it, `Enter`/`F3` (with `Shift` for previous) navigate matches. Uses DOM TreeWalker to highlight text nodes with `<mark>` elements; highlights are cleared on close or new search.
- **Quick index:** `Ctrl+Shift+A` opens a popup with a live-filtering index of all tabs and their headings (rebuilt on open). Multi-token filter scored by heading match + tab name match; `↑`/`↓`/Enter or click switches to the item's tab and scrolls to the heading (headings without goldmark IDs get fallback IDs; `scroll-margin-top` keeps them below the tab bar).
- **Diff view:** each tab has a secondary Git diff view next to its rendered markdown, toggled by the ± toolbar button or `Ctrl+Shift+D` — per-tab, only the active tab's view switches. Go ships the raw unified diff with the tab payload (`gitDiff`: staged+unstaged vs HEAD, `--cached` fallback in commit-less repos, untracked files diffed against `/dev/null`); the page parses and renders it GitHub-style (line-number gutters, hunk rows, add/del colors, +N/−M stats, empty states per status). Diff mode persists per tab in `sessionStorage`. Search is scoped to the *visible* view so hidden content is never matched.
- **Print:** 🖨 toolbar button or `Ctrl/Cmd+P` prints only the active tab (tab panels + chrome are `display:none` in `@media print`; the dark theme is forced to the light palette and the viewer zoom is reset there). `window.print()` works in WebKitGTK and WebView2 but **not** in WKWebView, so on macOS the page calls the `nativePrint` binding instead (`print_darwin.go` runs an `NSPrintOperation` via `runOperationModalForWindow:` with a real delegate, dispatched to the main queue).
- **Help dialog:** `?` toolbar button or `Ctrl+?` toggles a modal listing all shortcuts (`Esc`/click outside closes). The shortcut list is static HTML in `template.html` — keep it in sync when adding shortcuts.
- **macOS menu:** `menu_darwin.go` (cgo/Cocoa) installs an app + Edit menu after `webview.New` — webview creates none, and Cocoa only dispatches Cmd+C/V/X/A/Z via menu key equivalents. Don't add menu items whose key equivalents clash with JS shortcuts (e.g. Cmd+F, Cmd+W). `Ctrl+C` is mapped to `execCommand('copy')` in JS on macOS.
- **Tab management:** `Ctrl+Tab`/`Ctrl+PgDown` switch to next tab, `Ctrl+Shift+Tab`/`Ctrl+PgUp` to previous. `Ctrl+W` or middle-click closes a tab. Tabs can be rearranged: drag a tab to reposition it (HTML5 DnD on `#tabs`, an edge highlight marks the insertion side, pinned tabs are neither draggable nor drop targets), or right-click a tab for a custom context menu (`oncontextmenu` on `.tab` with `preventDefault`, replacing the native webview menu on tabs only) with Move to first/last, Pin/Unpin, Close and Reload. Pinning is Chrome-style: pinned tabs group at the far left, render compact with a 📌 glyph and no close button, and are immune to `Ctrl+W`/middle-click (`closeTab` guards on `isPinned`); unpinning restores the tab's remembered pre-pin slot. DOM order *is* the visual order, so `Ctrl+Tab` cycling and next-tab-on-close follow reordering for free. Order, pins and remembered slots persist in the existing `sessionStorage` view state (`order`, `pinned`, `pinPos`) and are re-applied in `restoreViewState` after `initTabs` rebuilds tabs from the Go payload — no Go-side sync needed, since Go's list stays the source of truth for *which* files are open. `Ctrl/Cmd+O` calls the `openFileDialog` binding, which shows a native multi-select picker (`dialog_darwin.go` NSOpenPanel, `dialog_linux.go` GTK) starting in the active tab's folder and opens each file via `addTabForFile`. Tabs wrap onto as many rows as needed inside `.tabs` (flex-wrap) while the toolbar stays pinned to the right edge; `updateTabBarHeight()` keeps `--tabbar-h` in sync with the measured bar height and the search-bar offset and heading `scroll-margin-top` derive from it. The Tab shortcut matches `e.key === 'Tab'` **or** `e.code === 'Tab'`: WebKitGTK delivers Shift+Tab as the keyval ISO_Left_Tab, which reaches the DOM as `key: "Unidentified"` (code stays `Tab`), so key-only matching silently dropped Ctrl+Shift+Tab on Linux.

## CI / Releases

- `.github/workflows/build.yml` runs `make` + `go test` on native runners (CGO, no cross-compiling): Linux amd64/arm64 on Ubuntu 22.04 (older glibc for compatibility), macOS arm64/amd64.
- CI builds with current stable Go, not go.mod's 1.22: Go 1.22 + current Apple `ld` produces macOS binaries with an invalid code signature (SIGKILL on launch). A smoke-test step runs each binary (and `codesign --verify` on macOS arm64; Intel binaries are unsigned).
- Pushing a `v*` tag also creates a GitHub release with `md-viewer_<version>_<os>_<arch>.tar.gz` archives and `checksums.txt`.
- The Homebrew formula (`vukasin-nikodijevic/homebrew-tap`) installs these release binaries, not a source build: on Linux a source build drags in Homebrew's entire webkitgtk stack. The release job renders `packaging/homebrew/md-viewer.rb.in` with `render-formula.sh` and pushes it to the tap (secret `TAP_GITHUB_TOKEN`) — edit the template here, not the tap copy.

## Constraints

- Don't switch back to `webview.SetHtml()` — it breaks Reload. The page origin uses a random port per run, so `localStorage` doesn't persist across runs; keep all storage calls wrapped in try/catch.
- Dependencies must be pinned to versions compatible with Go 1.22 (e.g. fsnotify v1.7.0, not v1.10+).
- `webview_go` is vendored (`third_party/webview_go` + `replace` in go.mod) with a one-line patch: upstream's GTK `eval_impl` finds the webkit library via `dlopen("libwebkit2gtk-4.1.so", RTLD_NOLOAD)`, which never matches the loaded SONAME (`libwebkit2gtk-4.1.so.0`) on runtime-only systems, so `w.Eval()` was a silent no-op on Linux (open-dialog tab loads, live reload and CLI multi-open all dead). The vendored copy adds the SONAMEs to the lookup list. Upstream has been dormant since 2024-08; drop the `replace` if it ever ships a fix.

## Conventions

- Module path: `md-viewer`
- Binary name: `md-viewer`
- No external CSS/JS; all styling is embedded inline in the HTML template
