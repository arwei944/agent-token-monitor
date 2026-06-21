# 本地智能体 Token 监控服务

聚合本机 **Hermes**（`state.db` + 桌面日志）、**OpenCode**（`opencode.db`）、可选 **9router** `usage.json` 的 Token 消耗，提供本地 HTTP 仪表盘。

## 启动

```powershell
cd C:\Users\Administrator\low-entropy-core\examples\agent-token-monitor
go build -o agent-token-monitor.exe .
.\agent-token-monitor.exe -addr :8092
```

浏览器打开：http://127.0.0.1:8092/

## API

- `GET /api/summary` — 汇总与各智能体明细
- `GET /api/refresh` — 立即重新采集
- `GET /api/versions` — 版本列表
- `GET /api/health` — 健康检查

## 安装为登录自启（计划任务）

```powershell
powershell -ExecutionPolicy Bypass -File .\install-service.ps1
```

## Pake 桌面壳（exe）

用你仓库里的 [arwei944/Pake](https://github.com/arwei944/Pake) / 全局 `pake-cli` 把图表页打成 **WebView2 桌面应用**（需本机 `:8092` 后端在跑）：

```powershell
.\build-pake-desktop.ps1    # 生成 Agent Token Monitor.exe
.\launch-pake-desktop.ps1   # 启后端 + 开桌面窗
```

详见 `docs/PAKE_DESKTOP.md`。

**本机缺 VS/SDK、链接报 `ws2_32.lib` 时**：用 **GitHub Actions 在线构建** → `docs/PAKE_ONLINE_BUILD.md`。

## 扩展新智能体

在 `adapters.go` / `collector.go` 增加 Adapter，并在 `composeCollect` 中注册即可。