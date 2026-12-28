# 文件大小

在 Winc 状态栏右侧直接显示当前文件的大小。切换编辑器或保存文件后自动更新，点击数值会以通知显示精确字节数。

## 环境要求

- 运行时无需安装任何工具链：`bin/` 中已提供 macOS、Linux（amd64 / arm64）与 Windows（amd64）预编译二进制。
- 仅从源码构建时需要 Go 1.21+。

## 安装

在 Winc 中打开「设置 → 插件 → 添加插件 → 加载开发插件」，选择本目录。首次启用时批准启动脚本/二进制进程与工作区文件权限。macOS / Linux 下 `bin/file-size.sh` 需有可执行权限（`chmod +x bin/file-size.sh`），GitHub Actions 提交时会保留该权限。

## 实现方式

`main.go` 是插件源码，编译为 `bin/file-size-<系统>-<架构>`（Windows 为 `bin/file-size.exe`）。Winc 在 macOS / Linux 启动 `bin/file-size.sh`，由它按 `uname -s` / `uname -m` 选择对应二进制；在 Windows 直接启动 `bin/file-size.exe`。进程通过标准输入/输出上的 JSON-RPC 与 Winc 通信，监听 `winc/activeEditorChanged` 跟踪当前编辑器，对已保存到磁盘的文件用 `os.Stat` 测量大小，再用 `winc/setStatus`（`align: "right"`）把换算后的数值（B / KB / MB / GB）写到状态栏。

## 构建

`.github/workflows/build.yml` 会在改动 Go 源码的推送时（也支持手动 `workflow_dispatch`）构建并提交全部二进制到 `bin/`，无需在本机编译。工作流先运行 `gofmt`、`go vet`、`go test`，再以 `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"` 交叉编译各目标、上传构建产物，并用 `[skip ci]` 提交以免循环触发。

## 说明

- 显示的是已保存到磁盘的文件大小，不含未保存的编辑内容。
- 只有工作区文件夹内的文件路径对插件可见（`file` 工作区权限），工作区以外的文件不显示大小。
- 不支持代码插件的 Winc 版本（低于 0.4.0）请使用之前的声明式按钮版本。

## 发布

将本目录放在仓库的 `plugins/<目录>/` 下。向 Winc Registry 提交前，请先选定许可证、将许可证文本保存为 `LICENSE`，并在清单的 `license` 字段填写对应的许可证声明。
