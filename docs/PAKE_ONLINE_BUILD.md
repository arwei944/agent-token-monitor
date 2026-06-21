# 在线构建 Windows 桌面包（GitHub Actions）

本机缺少 **Visual Studio / Windows SDK** 时，用 **GitHub `windows-latest` 跑 Pake**，云端自带 MSVC，可正常链接 `ws2_32.lib` 等。

## 触发方式

在 **GitHub → Actions → Build Windows Desktop → Run workflow** 触发；使用 `windows-latest`（自带 VS/SDK）执行 `pake-cli`。
2. 或推送 tag：`git tag v5.9.5 && git push origin v5.9.5`（tag 推送会自动跑）

## 产物（Artifacts）

构建完成后下载 **`windows-desktop-<ref>`**，内含：

| 文件 | 说明 |
|------|------|
| `agent-token-monitor.exe` | Go 采集 + `:8092` API |
| `Agent Token Monitor.exe` / `.msi` | Pake WebView2 壳（内嵌 URL 为 `http://127.0.0.1:8092/charting.html`） |

## 使用方式

1. 先运行 **`agent-token-monitor.exe`**（或 `launch-pake-desktop.ps1` 会代启）
2. 再打开 **Pake 生成的桌面 exe**

Pake 壳**不会**内嵌 Go 服务；必须本机 8092 可达。

## 本地仍失败时

- `link: extra operand` → Git `usr\bin\link` 冲突，见脚本 `build-pake-desktop.ps1`
- `could not open ws2_32.lib` → 装 **VS 2022 Build Tools（C++）**，或改用本在线构建

## 相关文件

- `.github/workflows/build-windows-desktop.yml`