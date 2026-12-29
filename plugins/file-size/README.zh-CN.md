# 文件大小

在 Winc 状态栏插件项分组的开头直接显示当前文件的大小。切换编辑器或保存文件后自动更新。

## 环境要求

- 运行时无需安装任何工具链：Winc 会根据当前系统与 CPU 架构从本仓库的 GitHub Release 下载预编译二进制（`main.binaries`），校验 SHA-256 与大小后解压到 `${plugin:dir}/.winc-bin/`。
- 仅从源码构建时需要 Go 1.21+。

## 安装

从 Winc Registry 安装（需要 Winc 0.4.0 及以上版本）；也可以在二进制解压后通过「设置 → 插件 → 添加插件 → 加载开发插件」选择本目录。首次启用时批准进程与工作区文件权限。

## 实现方式

`main.go` 是插件源码。进程通过标准输入/输出上的 JSON-RPC 与 Winc 通信，监听 `winc/activeEditorChanged` 跟踪当前编辑器。清单中设置了 `main.documents: ["*"]`，因此 Winc 会为任何打开的文本文件启动该进程并跟踪它。对已保存到磁盘的文件用 `os.Stat` 测量大小，再用 `winc/setStatus`（`align: "left"`）把换算后的数值（B / KB / MB / GB）写到状态栏。

## 数据处理

- 读取：stdin 上来自 Winc 的 JSON-RPC 通知。由于 `main.documents` 设为 `["*"]`，Winc 会跟踪所有打开的文本文件并发送其完整内容与增量修改（`winc/documentOpened`、`winc/documentChanged`、`winc/documentClosed`）；插件不使用这些文本内容，只从 `winc/activeEditorChanged` 取文件路径，并用 `os.Stat` 读取工作区文件的磁盘大小。不会分析或使用文件内容。
- 保存：仅内存中的当前路径与最近一次测量的大小，不写入任何文件或配置。
- 发送：通过 stdout 向 Winc 发送 `winc/setStatus` 与 `winc/notify`；不向任何外部服务发送数据。唯一的下载是已注册 GitHub Release 中的预编译二进制压缩包，并经 SHA-256 校验。

## 构建

`.github/workflows/build.yml` 运行 `gofmt`、`go vet`、`go test`，以 `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"` 交叉编译 6 个系统/架构目标，打包为 `file-size-<os>-<arch>.zip`，更新 `plugin.json` 中的 `main.binaries` 下载地址、SHA-256 与大小，并发布到 GitHub Release。不在本机编译二进制。

## 说明

- 显示的是已保存到磁盘的文件大小，不含未保存的编辑内容。
- 只有工作区文件夹内的文件路径对插件可见（`file` 工作区权限），工作区以外的文件不显示大小。
- 不支持代码插件的 Winc 版本（低于 0.4.0）无法安装本插件。
