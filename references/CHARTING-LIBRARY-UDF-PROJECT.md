# Charting Library + UDF 立项说明

> 版本 **5.0.0-UDF** · 端口 `8092`  
> 后端：**Go 原生 UDF**（不依赖 Node）  
> 前端：**需自行放置 TradingView Charting Library 授权包**

## 1. 架构

```
┌─────────────────────────────┐     GET /udf/*      ┌──────────────────┐
│ charting.html               │ ◄────────────────── │ agent-token-monitor │
│ TradingView.widget          │                     │ udf.go           │
│ UDFCompatibleDatafeed       │                     │ agentCandles()   │
└─────────────────────────────┘                     │ monitor_snapshots│
        │                                           └──────────────────┘
        │ 指标 / 绘图 / 多周期（CL 全功能）
        ▼
  static/charting_library/   ← 您从 TV 获取的 zip
  static/datafeeds/udf/      ← zip 内 datafeeds 目录
```

| 页面 | 引擎 | 用途 |
|------|------|------|
| `/` → `index.html` | Lightweight Charts | 轻量累计+量柱（已上线） |
| `/charting.html` | **Charting Library** | 完整 Supercharts（需授权文件） |

## 2. 获取 Charting Library

### 方案 A（默认 · 已启用）

**无需 zip**。`charting.html` 已接 TV 官方托管 CDN + 本机 UDF。见 `scripts/CHARTING-ONE-CLICK.md`。

### 方案 B（离线自托管）

1. 在 [TradingView Charting Library](https://www.tradingview.com/charting-library/) 申请访问（需签署许可）。
2. 解压后将以下内容复制到本工程 `static/`：

```
static/
  charting_library/          # 整个目录（含 charting_library.standalone.js 或 .js）
  datafeeds/
    udf/
      dist/
        bundle.js            # UDF 适配器
      README.md
```

3. 打开 `http://127.0.0.1:8092/charting.html`  
   - 若缺少文件，页面会显示 **安装清单**，不会白屏报错。

## 3. UDF 端点（已实现）

Base URL：`http://127.0.0.1:8092/udf`

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/udf/config` | 支持周期 `30S`,`1`,`5`,`15`,`60` |
| GET | `/udf/time` | 服务器 Unix 秒 |
| GET | `/udf/symbols?symbol=hermes` | 品种元数据 |
| GET | `/udf/search?query=her` | 11 Canonical 搜索 |
| GET | `/udf/history?symbol=hermes&resolution=1&from=&to=&countback=` | OHLCV 数组 |

### history 与 Token 语义

数据来自现有 `agentCandles()`（与 `/api/kline` 同源）：

| 字段 | 含义 |
|------|------|
| `o/h/l/c` | 该周期内 **会话累计 Token** 的起/高/低/末 |
| `v` | 该周期 **实时消耗**（快照差分之和） |

`resolution` 映射：

| UDF | 桶长 |
|-----|------|
| `30S` | 30 秒 |
| `1` | 1 分钟 |
| `5` | 5 分钟 |
| `15` | 15 分钟 |
| `60` | 60 分钟 |

品种 ticker：`mimo`, `hermes`, `work`, …（见 `registry.go` CanonicalTen）  
全名：`AGENTS:hermes`

## 4. 自测（无需 Charting Library）

```bash
curl -s http://127.0.0.1:8092/udf/config
curl -s "http://127.0.0.1:8092/udf/symbols?symbol=hermes"
curl -s "http://127.0.0.1:8092/udf/history?symbol=hermes&resolution=1&countback=30&to=$(date +%s)"
```

期望：`history` 返回 `{"s":"ok","t":[...],"o":[...],...}` 或 `no_data`（尚无快照时）。

## 5. widget 配置要点（charting.html 已写好）

```javascript
datafeed: new Datafeeds.UDFCompatibleDatafeed('http://127.0.0.1:8092/udf', undefined, {
  maxResponseLength: 5000,
  expectedOrder: 'latestFirst', // 若 K 线倒置可改为默认
}),
symbol: 'AGENTS:hermes',
interval: '1',
locale: 'zh',
```

实时推送：UDF 默认 **轮询**；后续可在 Go 侧加 `/udf/quotes` 或自定义 `subscribeBars` 轮询 `history` 最近 2 根。

## 6. 与 `/api/kline` 关系

| API | 消费者 |
|-----|--------|
| `/api/kline` | `index.html`（含 `cum_line` 折线） |
| `/udf/history` | Charting Library（OHLCV 柱） |

二者共用 `candles.go` 聚合，**会话基线**一致。

## 7. 后续迭代

- [ ] `subscribeBars` 5s 轮询刷新最后一根  
- [ ] `/udf/quotes` 最新累计价  
- [ ] 主图叠加 `cum_line` 为 **线形 study**（需 CL 自定义 study 或第二 datafeed）  
- [ ] 会话归零时通知 chart `resetCache`  

## 8. 相关文件

| 文件 | 版本 |
|------|------|
| `udf.go` | 5.0.0 |
| `static/charting.html` | 5.0.0 |
| `references/TV-vs-Token-KLINE-COMPARE.md` | 差距清单 |