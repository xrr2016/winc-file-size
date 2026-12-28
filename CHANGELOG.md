# Changelog

## 0.4.0

- Ship prebuilt Go binaries in `bin/` built by GitHub Actions; no Go toolchain needed at runtime. macOS / Linux use an architecture-selecting launcher script, Windows uses `file-size.exe`.

## 0.3.0

- Rewritten in Go (`main.go`, launched via `go run`); requires Go on PATH instead of Python 3. Same status bar behavior.

## 0.2.0

- Rewritten as a code plugin (Winc >= 0.4.0): shows the current file's size directly in the status bar via `winc/setStatus`, updated on editor switch and save.

## 0.1.0

- First version: status bar button that shows the current file's size.
