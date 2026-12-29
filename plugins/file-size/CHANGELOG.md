# Changelog

## 0.5.2

- Add `main.documents: ["*"]` to the published manifest so Winc starts the process and shows the status item when installed from the Registry. Winc now follows every open text document and sends its text; the plugin ignores that content and still only uses the file path and on-disk size.
- Build workflow now fails when the release tag `native-v<version>` already exists, so publishing never overwrites an already-registered release and invalidates its checksums.

## 0.5.1

- Clear the status item when the active editor has no path (image, terminal, untitled buffer) instead of keeping the previous file's size.
- Narrow the blanket `process` permission to the plugin's own two binaries (`file-size` / `file-size.exe`).
- Registry ID aligned to `coldstoneboy.file-size` in both manifests.

## 0.5.0

- Prepared for Winc Registry: `plugins/file-size/` layout, two-segment ID, MIT `LICENSE`, `license` field, `winc >=0.4.0`, and `main.binaries` for six OS/architecture release archives extracted to `.winc-bin/`. Data handling documented in the READMEs. Status item now uses `align: "left"` and click-to-notify was removed.
- JSON-RPC 2.0 request compliance: requests with an `id` whose method is unknown (e.g. `winc/unknown` from `wp test`) now get an error reply with code `-32601`; unknown notifications and replies without `method` are ignored.

## 0.4.0

- Ship prebuilt Go binaries in `bin/` built by GitHub Actions; no Go toolchain needed at runtime. macOS / Linux use an architecture-selecting launcher script, Windows uses `file-size.exe`.

## 0.3.0

- Rewritten in Go (`main.go`, launched via `go run`); requires Go on PATH instead of Python 3. Same status bar behavior.

## 0.2.0

- Rewritten as a code plugin (Winc >= 0.4.0): shows the current file's size directly in the status bar via `winc/setStatus`, updated on editor switch and save.

## 0.1.0

- First version: status bar button that shows the current file's size.
