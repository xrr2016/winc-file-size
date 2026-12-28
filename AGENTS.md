# AGENTS.md

Winc Registry plugin repository. The plugin lives in `plugins/file-size/` — see [`plugins/file-size/AGENTS.md`](plugins/file-size/AGENTS.md) for protocol, manifest, and verification details.

- Build/release workflow: `.github/workflows/build.yml` (6 OS/arch ZIPs + `main.binaries` hashes in a GitHub Release). Binaries are built in CI, never committed.
- Publishing steps and placeholders to confirm: `REGISTRY.md`.
