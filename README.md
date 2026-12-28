# File Size

A Winc code plugin that shows the current file's size directly in the status bar, on the right side. The value updates when you switch editors or save the file, and clicking the size shows the exact byte count in a notification.

## Requirements

- None at runtime: prebuilt binaries in `bin/` cover macOS, Linux (amd64 / arm64) and Windows (amd64).
- Go 1.21+ is only needed to build from source.

## Install

In Winc, open Settings → Plugins → Add Plugin → Load Development Plugin and select this directory. Approve the launcher/binary process and workspace file permissions the first time you enable the plugin. On macOS / Linux, `bin/file-size.sh` must be executable (`chmod +x bin/file-size.sh`), which GitHub Actions preserves when committing it.

## How it works

`main.go` is the plugin source, compiled into `bin/file-size-<os>-<arch>` (Windows: `bin/file-size.exe`). Winc starts `bin/file-size.sh` on macOS / Linux — which selects the binary by `uname -s` / `uname -m` — and `bin/file-size.exe` on Windows. The process reads JSON-RPC messages from Winc over stdin / stdout and tracks the active editor through `winc/activeEditorChanged`. For a file-backed document it measures the size on disk with `os.Stat` and publishes the formatted value (B / KB / MB / GB) to the status bar with `winc/setStatus` (`align: "right"`).

## Building

`.github/workflows/build.yml` builds and commits all binaries into `bin/` on pushes that touch the Go sources (and via manual `workflow_dispatch`), so binaries are never compiled locally. It runs `gofmt`, `go vet`, `go test`, then cross-compiles each target with `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`, uploads them as artifacts and commits them with `[skip ci]` to avoid re-triggering itself.

## Notes

- The size shown is the file as saved on disk; unsaved buffer changes are not counted.
- The path is only visible for files inside the open workspace folder (the `file` / workspace permission). Files outside any workspace show no size.
- In Winc versions without code plugin support (below 0.4.0), use the previous declarative button version instead.

## Publishing

Keep this directory under `plugins/<directory>/` in your repository. Before submitting the plugin to Winc Registry, choose a license, add its text as `LICENSE`, and set the manifest's `license` field to the corresponding license declaration.
