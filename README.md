# Galunch

Galunch 是一款使用 Go 和 Wails v2 构建的视觉小说启动器。Windows 版直接运行本地 EXE，macOS 版通过 Wine 启动。游戏记录和插画都保存在本机。

## 下载与运行

在 [Releases](https://github.com/cnuo774-hash/galunch/releases/latest) 中按系统选择文件。

| 系统 | 文件 | 使用方式 |
| --- | --- | --- |
| Windows x64（Intel、AMD） | `Galunch-windows-x64.exe` | 双击运行 |
| Windows ARM64 | `Galunch-windows-arm64.exe` | 双击运行 |
| macOS（Apple Silicon、Intel） | `Galunch-macOS-universal.zip` | 解压后将 Galunch.app 移到「应用程序」 |

Windows 版需要 Microsoft Edge WebView2 运行时。已内嵌安装引导程序，缺少运行时时会提示联网安装。也可以从 [Microsoft WebView2](https://developer.microsoft.com/microsoft-edge/webview2/) 获取运行时。

macOS 版需要 [Wine](https://github.com/Gcenx/macOS_Wine_builds/releases)。若未自动找到，可以在「Wine 设置」选择 `wine`、`wine64` 或已有启动脚本。Apple Silicon 上的 Intel 版 Wine 需要 Rosetta。

发布包不包含游戏、游戏插画或 Wine。Windows 程序未使用代码签名证书，macOS 版使用本地临时签名，未进行 Apple 公证。

## 游戏库

- 点击「添加游戏」，可一次选择多个游戏主程序。Galunch 会记录文件位置，从 EXE 提取图标，并在游戏所在目录中启动。没有可读图标时使用通用游戏图标。
- 点击卡片或用左右方向键切换游戏，点击「启动游戏」或卡片上的播放按钮运行。可按名称、EXE 文件名搜索，也可以按最近启动、名称、时长、添加顺序排序。
- 点击铅笔按钮修改名称或自定义插画。Windows 支持 JPG、PNG、WebP，macOS 还支持 HEIC 和 HEIF。拖动预览图调整取景，保存后会同步更新背景和封面。「恢复默认」可恢复原图，没有原图时显示渐变背景。
- 游戏移动或改名后，在「编辑游戏」中重新选择 EXE 或粘贴完整路径并保存。名称、插画、游玩记录都会保留。启动时若找不到文件，会直接进入编辑窗口。

| 操作 | Windows | macOS |
| --- | --- | --- |
| 添加游戏 | Ctrl + O | ⌘ O |
| 搜索游戏 | Ctrl + K | ⌘ K |
| 切换游戏 | ← / → | ← / → |

计时跟随所选 EXE 或 Wine 进程。若游戏启动器另开进程后马上退出，请关联实际的游戏主程序。游戏运行中关闭窗口，Windows 会将其最小化到任务栏，macOS 会隐藏窗口。退出 Galunch 时会保存截至退出时的时长。

## 数据与备份

Windows 的游戏库位于 `%APPDATA%\Galunch\`，macOS 位于 `~/Library/Application Support/Galunch/`。备份时请先退出应用，复制整个目录。迁移到其他电脑后，按需重新选择游戏 EXE。

- `library.json` 保存游戏路径、名称、图标、游玩记录和设置。
- `artwork/` 保存本地插画副本。默认图按游戏 ID 命名为 `<ID>.jpg`。

## 从源码构建

需要 Go 1.26。前端直接嵌入程序，构建时无需 npm。macOS 本机构建还需要 Xcode Command Line Tools。

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
go test ./...
```

将 Go 的 bin 目录加入 PATH 后，按目标平台执行对应命令。

```sh
wails build -s -platform windows/amd64 -webview2 embed -trimpath -o Galunch-windows-x64.exe
wails build -s -platform windows/arm64 -webview2 embed -trimpath -o Galunch-windows-arm64.exe
wails build -s -platform darwin/universal -trimpath
```

产物位于 `build/bin/`。Windows 测试使用临时测试程序验证原生启动、中文路径、工作目录、重复启动拦截和时长保存，不会打开个人游戏。
