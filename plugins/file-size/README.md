# File Size

A Winc code plugin that shows the current file's size directly in the status bar, at the start of the plugin status item group. The value updates when you switch editors or save the file.

## Requirements

- None at runtime: Winc downloads the prebuilt binary for your OS and CPU architecture from this repository's GitHub releases (`main.binaries`), verifies its SHA-256 and size, and extracts it to `${plugin:dir}/.winc-bin/`.
- Go 1.21+ is only needed to build from source.

## Install

Install from the Winc Registry (Winc >= 0.4.0), or load this directory via Settings → Plugins → Add Plugin → Load Development Plugin after the binaries have been extracted. Approve the process and workspace file permissions on first enable.

## How it works

`main.go` is the plugin source. The process reads JSON-RPC messages from Winc over stdin / stdout and tracks the active editor through `winc/activeEditorChanged`. The manifest sets `main.documents: ["*"]`, so Winc starts the process for any opened text document and follows it. For a file-backed document the plugin measures the size on disk with `os.Stat` and publishes the formatted value (B / KB / MB / GB) to the status bar with `winc/setStatus` (`align: "left"`).

## Data handling

- Reads: JSON-RPC messages from Winc on stdin. Because `main.documents` is `["*"]`, Winc follows every opened text document and sends its full text and edits (`winc/documentOpened`, `winc/documentChanged`, `winc/documentClosed`); the plugin ignores that text and only uses the file path from `winc/activeEditorChanged`, plus the on-disk size of the active workspace file via `os.Stat`. File contents are not analyzed or used.
- Stores: only in-memory state (current path and last measured size); no files, caches or settings are written.
- Sends: `winc/setStatus` and `winc/notify` messages on stdout back to Winc. No data is sent to any external service. The only network download is the prebuilt binary archive from the registered GitHub release, verified by SHA-256.

## Building

`.github/workflows/build.yml` runs `gofmt`, `go vet`, `go test`, cross-compiles six OS/architecture targets with `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`, packages each binary into `file-size-<os>-<arch>.zip`, updates `main.binaries` URLs/SHA-256/size in `plugin.json`, and publishes them in a GitHub Release. Binaries are not compiled locally.

## Notes

- The size shown is the file as saved on disk; unsaved buffer changes are not counted.
- The path is only visible for files inside the open workspace folder (the `file` / workspace permission). Files outside any workspace show no size.
- Winc versions without code plugin support (below 0.4.0) cannot install this plugin.
