# AGENTS.md

Winc **code plugin** (`type: "code"`, Winc >= 0.4.0). Go source `main.go` (+ `go.mod`, `main_test.go`), `plugin.json`, `locales/*.json`, prebuilt binaries in `bin/`, CI in `.github/workflows/build.yml`. No third-party Go dependencies; binaries are built by GitHub Actions, not locally.

## Runtime / protocol
- The launched binary is a long-lived child process speaking JSON-RPC over stdin/stdout with `Content-Length` headers, blank line, then UTF-8 body. **Never print to stdout** — unframed output breaks the Winc protocol; log to stderr instead.
- Outgoing messages are notifications (`{"jsonrpc":"2.0","method":...,"params":...}`) with no `id` or reply correlation.
- Handled methods: `winc/initialize`, `winc/settingsChanged`, `winc/activeEditorChanged`, `winc/documentSaved`, `winc/statusClicked`, `winc/exit`. `documentSaved` refreshes only when `params.path == state.path`; a non-string/missing `path` on `activeEditorChanged` keeps the previously tracked path.
- Status item `id: "size"` is shared between `winc/setStatus` (`align: "right"`) and `winc/statusClicked`; rename both together. Clearing sends `"text": null` and no tooltip/align.
- Size comes from `os.Stat` on disk: unsaved buffer changes are excluded, and paths outside the workspace (no `file` permission) show no size. Tooltip/notification strings hardcode Chinese `字节`.

## Manifest & binaries
- `main.command` has no CPU-arch selector: `default` = `${plugin:dir}/bin/file-size.sh` (POSIX launcher picks `file-size-<os>-<arch>` via `uname -s`/`uname -m`), `windows` = `${plugin:dir}/bin/file-size.exe`. Launcher and binaries need executable bits; `main.files` must list each binary explicitly because directories are not packed.
- Permissions: blanket `"process"` plus `{"kind":"file","scope":"workspace"}`. Scoped `{"kind":"process","command":"${plugin:dir}/bin/file-size.exe"}` produced Winc's `权限未覆盖` warning for the Windows binary command (and `command: "go"` with args had the same issue for `go run`); do not narrow `process` back to a plugin path or command until verified in Winc. Approving `"process"` prompts the user once on first enable.
- Manifest name/description are `%plugin.name%` / `%plugin.description%` keys resolved from both `locales/en-US.json` and `locales/zh-CN.json` — update both when changing either.
- Keep `version` in `plugin.json` (currently `0.4.0`) aligned with `CHANGELOG.md`.

## Build & verification
- `.github/workflows/build.yml` runs on pushes touching Go sources (or `workflow_dispatch`): `gofmt`, `go vet`, `go test`, cross-compiles 5 targets with `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`, uploads artifacts, and commits `bin/*` with `[skip ci]` so it does not retrigger itself. Do not commit locally built binaries.
- Local checks: `gofmt -l .`, `go vet ./...`, `go test ./...`; `main_test.go` covers framing, size formatting, and event handling. Smoke-test the protocol with `Content-Length`-framed `winc/activeEditorChanged` + `winc/exit` piped into `go run main.go` (or a binary built into a temp dir).
- In Winc, load via Settings → Plugins → Add Plugin → Load Development Plugin. Registry submission: keep this directory at `plugins/<dir>/` in its repo, add `LICENSE`, and set the manifest's `license` field (currently absent).
