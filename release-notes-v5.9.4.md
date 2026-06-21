# v5.9.4

## TRAE Work CN（SOLO Lite）
- 根因：对话走 `solo_work_lite` / `cloud_agent`，本地日志不再写 `token_count=Some(...)`，侧栏卡在历史 **134700**。
- 新增 `llm_raw_chat_v2`（`TimingCostOriginEvent`）解析；无官方 token 时用 `server_processing_time`（ms）作可增长本地代理。
- 扫描算法 v2：`trae_log_scan_algo_version.txt` 触发全量重扫。

## Claude / Codeg
- 06:30（Asia/Shanghai）日锚基线：`EnsureClaudeCodegBaseline0630` + `jsonl_baseline.go`；启动不再 Rebase 清零。

## Hermes
- `state-snapshots/**/state.db` 排除双计；快照 repair + UDF 累计台阶修复。

## 运维
- `collectMu` 串行采集；`work` 采集验收测试（`collector_work_test.go`）。

**验证**：`go test ./...` · 图表 `http://127.0.0.1:8092/charting.html`（Ctrl+F5）