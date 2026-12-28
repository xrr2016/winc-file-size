# Publishing to Winc Registry

Prerequisites: a **public** GitHub repository for this directory, GitHub CLI (`gh`) authenticated, and a fork of `DEEIX-AI/winc-registry` (or write access to open PRs).

1. **Confirm placeholders** in `plugins/file-size/plugin.json`:
   - `id`: `coldstonestudio.file-size` assumes your GitHub handle is `coldstonestudio`; change both `id` and the registration filename if different. Do not use `winc.*` (official-only).
   - `license` / `LICENSE`: currently MIT, copyright holder `coldstonestudio`; adjust if you chose another license.
2. **Push to the default branch** (`master`/`main`). The workflow `.github/workflows/build.yml` runs `gofmt`, `go vet`, `go test`, builds 6 release ZIPs, fills real `main.binaries` URLs/SHA-256/size into `plugin.json`, commits that change with `[skip ci]`, and publishes GitHub Release `native-v0.5.0`. You can also trigger it manually via `workflow_dispatch`.
3. **Copy the full 40-char SHA of the commit that has the finalized `plugin.json`** (in the default branch's history), and get the numeric IDs:
   ```sh
   gh api repos/OWNER/REPO --jq '{repository: .full_name, owner_id: .owner.id, repository_id: .id}'
   ```
4. **Open a PR to `DEEIX-AI/winc-registry`** adding `plugins/coldstonestudio.file-size.toml` (no `index.json` changes — GitHub Actions generates it):
   ```toml
   repository = "OWNER/REPO"
   owner_id = 12345
   repository_id = 67890
   path = "plugins/file-size"
   version = "0.5.0"
   commit = "<full 40-char sha>"

   [[authors]]
   name = "coldstonestudio"
   github = "coldstonestudio"
   ```
   Describe the permissions (`process`, `file`/`workspace`) and link the workflow run that built the binaries.
5. **Alternative**: use [`wp`](https://github.com/Niox1337/wp) (`npm install -g winc-wp`, `gh auth login`, then `wp publish plugins/file-size`) to prepare the release and registration PR.

Requirements recap from the [Registry v1 spec](https://github.com/DEEIX-AI/winc-registry/blob/main/docs/plugins/README.md): `plugins/<dir>/` layout, unique two-segment ID, `LICENSE`, non-empty UTF-8 `README.md` (+ optional `README.zh-CN.md`), `main.binaries` for all 6 os/arch targets built by GitHub Actions from source in the same repo, pinned commit, and maintainer review.
