# AGENTS.md

Winc Registry plugin repository. There are **two manifests**:
- `plugins/file-size/plugin.json` — published Registry manifest (source of truth: `main.binaries`, `license`, localized `%plugin.name%`/`%plugin.description%`, `CHANGELOG.md`, `LICENSE`, READMEs).
- `plugin.json` at the repository root — dev-load shim only, because Winc's "Load Development Plugin" requires `plugin.json` directly in the selected directory (the root registration cannot be changed from code). Its `main.command` points into `plugins/file-size/.winc-bin/`. Keep `id`, `version`, `permissions`, and the JSON-RPC behavior in sync with the published manifest.

For local dev testing, build into the gitignored `plugins/file-size/.winc-bin/` (e.g. Windows: `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o .winc-bin/file-size.exe .` from `plugins/file-size/`). Release binaries are built by `.github/workflows/build.yml` (6 OS/arch ZIPs + `main.binaries` hashes in a GitHub Release) and never committed.

Publishing steps and placeholders to confirm: `REGISTRY.md`. See [`plugins/file-size/AGENTS.md`](plugins/file-size/AGENTS.md) for protocol and verification details.
