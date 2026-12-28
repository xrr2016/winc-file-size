# File Size

A Winc code plugin that shows the current file's size directly in the status bar, on the right side. The value updates when you switch editors or save the file, and clicking the size shows the exact byte count in a notification.

## Requirements

- Go toolchain on the `PATH` (`go` command)

## Install

In Winc, open Settings → Plugins → Add Plugin → Load Development Plugin and select this directory. Approve the Go process and workspace file permissions the first time you enable the plugin.

## How it works

`main.go` is the plugin's main process, started with `go run ${plugin:dir}/main.go`. It reads JSON-RPC messages from Winc over stdin / stdout and tracks the active editor through `winc/activeEditorChanged`. For a file-backed document it measures the size on disk with `os.Stat` and publishes the formatted value (B / KB / MB / GB) to the status bar with `winc/setStatus` (`align: "right"`).

## Notes

- The size shown is the file as saved on disk; unsaved buffer changes are not counted.
- The path is only visible for files inside the open workspace folder (the `file` / workspace permission). Files outside any workspace show no size.
- In Winc versions without code plugin support (below 0.4.0), use the previous declarative button version instead.

## Publishing

Keep this directory under `plugins/<directory>/` in your repository. Before submitting the plugin to Winc Registry, choose a license, add its text as `LICENSE`, and set the manifest's `license` field to the corresponding license declaration.
