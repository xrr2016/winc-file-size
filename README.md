# Winc File Size plugin

Repository for the `coldstonestudio.file-size` Winc code plugin. The plugin lives in [`plugins/file-size/`](plugins/file-size/) and shows the current file's size in Winc's status bar.

- Plugin documentation: [`plugins/file-size/README.md`](plugins/file-size/README.md) (中文: [`README.zh-CN.md`](plugins/file-size/README.zh-CN.md))
- Build workflow: [`.github/workflows/build.yml`](.github/workflows/build.yml) builds and releases the prebuilt binaries declared in `main.binaries` and fills their `sha256`/`size` values in the manifest.
- Registry registration: add `plugins/coldstonestudio.file-size.toml` to [DEEIX-AI/winc-registry](https://github.com/DEEIX-AI/winc-registry) with this repository's owner/repository IDs, path `plugins/file-size`, version `0.5.0` and the full commit SHA.
