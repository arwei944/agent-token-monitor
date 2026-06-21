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

## 扩展新智能体

在 `adapters.go` / `collector.go` 增加 Adapter，并在 `composeCollect` 中注册即可。