# 一键：Charting Library 可用性说明

## 默认（已配置，无需 zip）

`static/charting.html` 使用 TradingView **官方在线托管**（与文档 *Online Editors* 相同）：

- `https://charting-library.tradingview-widget.com/charting_library/`
- `datafeeds/udf/dist/bundle.js`（同源 CDN）

**数据**仍走本机 **`http://127.0.0.1:8092/udf`**（Go 实现，与 `/api/kline` 同源）。

打开：**http://127.0.0.1:8092/charting.html**

要求：本机可访问上述 CDN（与访问 TradingView 官网类似）。

## 离线 / 自托管（可选）

若需内网无外网：

1. 向 TradingView 申请 **charting_library** 私有仓库权限  
2. 解压到 `static/charting_library/` 与 `static/datafeeds/`  
3. 编辑 `charting.html`：`useLocal = true`，并改 `<script src>` 为 `/charting_library/...` 本地路径  

## 验证

```powershell
curl http://127.0.0.1:8092/udf/config
curl "http://127.0.0.1:8092/udf/history?symbol=hermes&resolution=1&countback=5&to=$([int][double]::GetUnixTimeSeconds((Get-Date).ToUniversalTime()))"
```

浏览器：指标栏、绘图栏、品种搜索（`AGENTS:*`）应可用。

## 会话归零

Charting Library 页顶 **会话归零** → `POST /api/baseline/reset` → 重载 widget。