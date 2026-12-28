# AGENTS.md

Winc Registry **code plugin** (`type: "code"`, Winc >= 0.4.0) at `plugins/file-size/`. Go source `main.go` (+ `go.mod`, `main_test.go`), `plugin.json`, `locales/*.json`, `LICENSE`, READMEs; CI at `.github/workflows/build.yml`. No third-party Go dependencies; binaries are built and released by GitHub Actions, never committed to the repo.

## Runtime / protocol
- The launched binary is a long-lived child process speaking JSON-RPC over stdin/stdout with `Content-Length` headers, blank line, then UTF-8 body. **Never print to stdout** — unframed output breaks the Winc protocol; log to stderr instead.
- Outgoing messages are notifications (`{"jsonrpc":"2.0","method":...,"params":...}`) with no `id` or reply correlation.
- Handled methods: `winc/initialize`, `winc/settingsChanged`, `winc/activeEditorChanged`, `winc/documentSaved`, `winc/statusClicked`, `winc/exit`. `documentSaved` refreshes only when `params.path == state.path`; a non-string/missing `path` on `activeEditorChanged` keeps the previously tracked path.
- Status item `id: "size"` is shared between `winc/setStatus` (`align: "left"`, the start of the plugin's right-side status item group — Winc's API has no absolute left-edge placement) and `winc/statusClicked`; rename both together. Clearing sends `"text": null` and no tooltip/align.
- Size comes from `os.Stat` on disk: unsaved buffer changes are excluded, and paths outside the workspace (no `file` permission) show no size. Tooltip/notification strings hardcode Chinese `字节`.

## Registry manifest
- `id` must have at least two dot-separated lowercase segments (`coldstonestudio.file-size` is an assumed placeholder based on the local user name — replace with your GitHub handle before registering; `winc.*` is official-only). `version` must match both `CHANGELOG.md` and the registration TOML.
- `main.binaries` pins six ZIPs (`macos|linux|windows` × `arm64|x64`) from a GitHub Release of this repo, each with `url`, `sha256` and `size`. Winc extracts the matching ZIP into `${plugin:dir}/.winc-bin/`; `main.command` points to `${plugin:dir}/.winc-bin/file-size` (macos/linux) and `.exe` (windows), so no launcher script or `main.files` binary list is needed.
- `license` (currently `MIT`) must match the non-empty UTF-8 `LICENSE` file. `%plugin.name%` / `%plugin.description%` resolve from both `locales/en-US.json` and `locales/zh-CN.json` — update both together. READMEs must disclose what data the program reads, stores and sends.
- Permissions: blanket `"process"` plus `{"kind":"file","scope":"workspace"}`. Scoped `{"kind":"process","command":"..."}` and `command: "go"` + `args` both produced Winc's `权限未覆盖` warning during local dev loads; do not narrow `process` until verified after binary extraction.

## Build & verification
- `.github/workflows/build.yml` checks formatting/vet/tests, cross-compiles the six targets with `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`, zips each binary at archive root as `file-size` / `file-size.exe`, fills real `main.binaries` URLs/SHA-256/size in `plugin.json` (committing with `[skip ci]`), and publishes the GitHub Release `native-v<version>`. Run `workflow_dispatch` once after pushing to a public GitHub repo before registering.
- Local checks: from `plugins/file-size/`, run `gofmt -l .`, `go vet ./...`, `go test ./...`; `main_test.go` covers framing, size formatting, and event handling. Smoke-test with `Content-Length`-framed `winc/activeEditorChanged` + `winc/exit` piped into `go run main.go`.
- Winc development loading: the existing root registration uses the root `plugin.json` shim, whose `main.command` points here to `.winc-bin/file-size[.exe]`. For local dev testing build the binary into `.winc-bin/` with `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o .winc-bin/file-size.exe .` (or `GOOS=linux/darwin` → `.winc-bin/file-size`). `.winc-bin/` is gitignored; never commit local binaries. Keep the root shim's `id`, `version`, `permissions` and `main.command` in sync with the published manifest here.
- Registry publishing: push to default branch, copy the full commit SHA, and open a PR to `DEEIX-AI/winc-registry` adding `plugins/<id>.toml` with `repository`, `owner_id`, `repository_id`, `path = "plugins/file-size"`, `version`, `commit` and `[[authors]]`; leave `index.json` to GitHub Actions.
