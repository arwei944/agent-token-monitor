# GitHub Token 监控面板参考（本机十位项目用）

> 调研日期：2026-06-21。本地面板：`agent-token-monitor`（静态 HTML + `/api/summary` 轮询）。

## 与本项目最相关（多智能体 / 本地日志）

| 项目 | Stars 量级 | 形态 | 可借鉴点 |
|------|------------|------|----------|
| [junhoyeo/tokscale](https://github.com/junhoyeo/tokscale) | 高 | CLI + **TUI + Web 仪表盘** | 支持 **OpenCode、Claude、Codex、Cursor、Hermes、Trae、MiMo、Grok** 等 25+；按客户端列出**数据路径**；输入/输出/费用分栏 |
| [VasiHemanth/tokentelemetry](https://github.com/VasiHemanth/tokentelemetry) | ~140 | **100% 本地 Web** | 统一看 **Token、费用、工具调用、会话**；明确支持 **Hermes Agent**；多 Agent 一张总览 |
| [JingbiaoMei/tokdash](https://github.com/JingbiaoMei/tokdash) | 中 | Web 分析 | **热力图 / 3D 可视化**、按模型费用排行 |
| [jmuncor/tokentap](https://github.com/jmuncor/tokentap) | 中 | **终端实时** | **MITM 拦截 API** 流量 → 实时 TUI（适合无落盘用量的客户端） |
| [phuryn/claude-usage](https://github.com/phuryn/claude-usage) | 中 | localhost 图表 | 读 `~/.claude` JSONL → **SQLite + 图表**；订阅额度进度条思路 |
| [milan-holes/ai-insights-extension](https://github.com/milan-holes/ai-insights-extension) | VS Code | 状态栏 + 仪表盘 | **今日 / 30 日**、提供商 **doughnut**、多路径表（Copilot/Claude/Codex） |

## 代理 / 网关类（补 tabbit、mimo 无落盘时）

| 项目 | 说明 |
|------|------|
| [Helicone/helicone](https://github.com/Helicone/helicone) | 开源 LLM 可观测；一行代理即可记 Token（需流量走代理） |
| [Portkey-AI/gateway](https://github.com/Portkey-AI/gateway) + OpenLLM Monitor | 网关侧 latency / token / cost |
| 本机 **9router** `db/data.sqlite` 表 `usageHistory` | `promptTokens` / `completionTokens` — 可作 MITM 补充源 |

## 我们已采纳 vs 可继续抄

**已做（v1.2+）**

- 十位固定名单 + **5s 后台采集**（对标 tokscale / ai-insights 近实时）
- 分智能体：**输入 / 输出 / 合计 / 状态 / 数据源路径**
- 多源适配：Claude JSONL、OpenCode/MiMo SQLite `step-finish`、Grok unified.jsonl、Trae 日志等
- macOS 风暗色玻璃 UI + 版本面板 + 观察流 feed

**v1.3 从 GitHub 借鉴**

- **占比横条**（tokdash / tokscale 的 provider breakdown）
- **缓存读取列**（Claude/MiMo cache — 对标 tokscale 明细）
- **运行中脉冲高亮**（ai-insights 状态栏语义）
- **轮询 5s** 与后端 `interval` 一致
- **增量 Δ**（两次 poll 间 total 变化 — tokentap 实时感）
- 本页 **参考链接区**（方便爸爸点开上游项目）

**后续可选（较重）**

- Tokscale 式 **TUI**（Ratatui）— 需新二进制，非当前静态页范围
- Tokentap 式 **系统代理** — 可挂 9router MITM，统一 tabbit/浏览器类客户端
- phuryn 式 **SQLite 历史库 + 日趋势图** — 需在 Go 里落 `snapshots` 表

## 数据路径对照（Tokscale 文档风格 · 本机十位）

| ID | 本机主要数据源 |
|----|----------------|
| mimo | `%USERPROFILE%\.local\share\mimocode\mimocode.db` → `part` / `step-finish` |
| freebuff | `%USERPROFILE%\.config\manicode\**\log.jsonl` |
| opencode | `%USERPROFILE%\.local\share\opencode\opencode.db` |
| claude / codeg | `%USERPROFILE%\.claude\projects\**\*.jsonl` |
| grok | `%USERPROFILE%\.grok\logs\unified.jsonl` |
| devin | `%APPDATA%\Devin\cli\sessions.db` |
| trae | `%APPDATA%\Trae CN\logs\*.log` |
| work | `%APPDATA%\TRAE SOLO CN\logs\*.log` + `%USERPROFILE%\.trae-cn\work` |
| tabbit | `%LOCALAPPDATA%\Tabbit\**`（ldb/log 扫描；常无标准 token 字段） |

## 许可

参考项目多为 MIT；本参考文档仅作内部设计笔记，不拷贝其 UI 资源。

## Tokscale 交叉核对（2026-06-21）

已全局安装：`npm install -g tokscale`。复跑脚本：`scripts/tokscale-crosscheck.ps1` → `scripts/tokscale-crosscheck.txt`。

| 本机十位 ID | Tokscale 是否直接出现 | 说明 |
|-------------|----------------------|------|
| claude / codeg | **Claude** 客户端 | `~/.claude/projects` JSONL |
| opencode | **OpenCode** | `~/.local/share/opencode/opencode.db` |
| grok | **Grok Build** + **Hermes Agent**（xai） | unified.jsonl / Hermes state |
| mimo | **OpenCode** 模型 `mimo-v2.5-free` | Tokscale 未单独 MiMo Code 客户端行；本面板用 `mimocode.db` |
| freebuff / devin / tabbit / trae / work | **未在默认报告前列** | 需 `tokscale trae` 子命令或本面板适配器；Tabbit 仍建议 9router MITM |
| Hermes | **Hermes Agent** | 与 grok 会话重叠统计 |

Tokscale 本机合计约 **3.14 亿** token（含 cache read），与本面板「十位加总」口径不同（本面板含 mimo cache 等更大累计）。