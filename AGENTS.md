# AGENTS.md

Winc **code plugin** (`type: "code"`, Winc >= 0.4.0). Single-file Go plugin: `main.go` (+ `go.mod`, `main_test.go`), `plugin.json`, `locales/*.json`. No third-party dependencies, build step, or CI.

## Runtime / protocol
- `main.go` is a long-lived child process speaking JSON-RPC over stdin/stdout with `Content-Length` headers, blank line, then UTF-8 body. **Never print to stdout** — unframed output breaks the Winc protocol; log to stderr instead.
- Outgoing messages are notifications (`{"jsonrpc":"2.0","method":...,"params":...}`) with no `id` or reply correlation.
- Handled methods: `winc/initialize`, `winc/settingsChanged`, `winc/activeEditorChanged`, `winc/documentSaved`, `winc/statusClicked`, `winc/exit`. `documentSaved` refreshes only when `params.path == state.path`; a non-string/missing `path` on `activeEditorChanged` keeps the previously tracked path.
- Status item `id: "size"` is shared between `winc/setStatus` (`align: "right"`) and `winc/statusClicked`; rename both together. Clearing sends `"text": null` and no tooltip/align.
- Size comes from `os.Stat` on disk: unsaved buffer changes are excluded, and paths outside the workspace (no `file` permission) show no size. Tooltip/notification strings hardcode Chinese `字节`.

## Manifest & locales
- `plugin.json` is the executable contract: `main.command` = `go run ${plugin:dir}/main.go` for all platforms, `main.files: ["go.mod"]`, `documents: ["*"]`. The manifest has no CPU-arch selector, so source distribution via `go run` avoids per-architecture binaries; Go strings are UTF-8 natively, so no encoding flag is needed.
- Required permissions: `process` for `go`, plus `file` scope `workspace`. Winc prompts for approval on first enable; new host interactions need matching permissions.
- Manifest name/description are `%plugin.name%` / `%plugin.description%` keys resolved from both `locales/en-US.json` and `locales/zh-CN.json` — update both when changing either.
- Keep `version` in `plugin.json` (currently `0.3.0`) aligned with `CHANGELOG.md`.

## Verification & publishing
- Run `gofmt -l .`, `go vet ./...`, `go test ./...`; `main_test.go` covers framing, size formatting, and event handling.
- Smoke-test the real process by piping `Content-Length`-framed `winc/activeEditorChanged` followed by `winc/exit` into `go run ${plugin:dir}/main.go` and checking the `winc/setStatus` frame. In Winc, load via Settings → Plugins → Add Plugin → Load Development Plugin.
- Registry submission: keep this directory at `plugins/<dir>/` in its repo, add `LICENSE`, and set the manifest's `license` field (currently absent).
