# TradingView 官方图表能力 vs Token K 线仪表盘 — 对比清单

> 整理日期：2026-06-21  
> 本工程图表引擎：**Lightweight Charts™ 4.2.2**（开源）  
> 业务语义：**主图 = 会话累计 Token · 量柱 = 周期实时消耗**

---

## 1. 先分清三条产品线

| 产品线 | 官方定位 | 授权 | 与本项目关系 |
|--------|----------|------|----------------|
| **Advanced Charts / Charting Library** | 网页端 **完整 Supercharts**（指标库、绘图库、布局、可选交易） | 商业授权 | **未接入**（需 license + 自托管 `charting_library/`） |
| **Lightweight Charts** | 高性能 **K 线/折线/量柱** 渲染内核 | Apache 2.0 | **已接入**（CDN） |
| **Token 监控 `index.html` v4.1** | 11 智能体会话 Token 可视化 | 自研 | 在 LW 之上叠 **观察列表 / 市场侧栏 / 基线归零** |

以下对比分两张表：

- **表 A**：TV **完整 Charting Library**（行业对标上限） vs 我们  
- **表 B**：**Lightweight Charts 官方能力** vs 我们（技术真实边界）

---

## 2. 表 A — Advanced Charts（完整 TV）vs Token K 线

状态图例：**✅ 已有** · **🟡 部分/替代** · **❌ 无** · **➖ 不适用（非行情）**

### 2.1 图表与序列类型

| TV 官方能力 | Token K 线现状 | 说明 |
|-------------|----------------|------|
| 蜡烛图 / 美国线 / 空心 K / Heikin Ashi | 🟡 曾用 K 线，**v4.1 主图改为 Area 累计曲线** | 业务选「累计曲线」非 OHLC 行情 |
| 折线 / 面积 / 基准线 | ✅ Area 主图 + Histogram 量 | LW 原生 `addAreaSeries` + `addHistogramSeries` |
| 柱状 OHLC（Bar） | ❌ | 可换 `addBarSeries`，未做 |
| 多品种叠加（Compare） | ❌ | 仅单智能体主图；列表切换品种 |
| 百分比 / 对数坐标 | ❌ | 仅线性 Token 数轴 |
| 反转坐标 | ❌ | |
| 成交量副图 | ✅ | 量 = `candles.v` 周期消耗 |
| 第二价格轴（叠加指标） | ❌ | |
| 点数图 / Renko / Kagi 等 | ❌ | 行情专用 |

### 2.2 时间轴与周期

| TV 官方能力 | Token K 线现状 | 说明 |
|-------------|----------------|------|
| 1s～月/年多级周期 | 🟡 **30s / 1m / 5m** 三档 | 采集 5s，桶由 `interval` 聚合 |
| 自定义区间 / Go to date | ❌ | 仅 `minutes` 窗口（API 默认 240） |
| 交易时段 / 休市断开 | ➖ | Token 7×24 连续 |
| 时区 / 交易所日历 | 🟡 UTC 秒时间戳 | 未做用户时区切换 |
| 会话分隔（日/周） | ❌ | |
| **Bar Replay** 回放 | ❌ | |

### 2.3 十字线与读数

| TV 官方能力 | Token K 线现状 | 说明 |
|-------------|----------------|------|
| 十字线（普通 / 磁吸） | ✅ `CrosshairMode.Magnet` 可切换 | 顶栏「⊕ 磁吸」 |
| OHLC 图例随十字线 | 🟡 **累计 + 实时消耗 + 段内高低** | 非股票 OHLC 语义 |
| 跟踪线 / Plus 按钮 | ❌ | |
| 测量工具（Shift+拖） | ❌ | |
| 价格标签在轴上 | ✅ LW 轴标签 | |

### 2.4 缩放与导航

| TV 官方能力 | Token K 线现状 | 说明 |
|-------------|----------------|------|
| 滚轮缩放 | ✅ `handleScale.mouseWheel` | |
| 拖拽平移 | ✅ | |
| 双指捏合 | ✅ `pinch: true` | |
| 框选放大 | ❌ | TV 有 Shift+框选 |
| 适应内容 / 重置 | ✅ ⟲ `fitContent` | |
| 滚到最新 | ✅ ⏭ `scrollToRealTime` | |
| 底栏 ± ◀ ▶ | ✅ | |
| 键盘快捷键 | ❌ | |

### 2.5 技术指标（Studies）

| TV 官方能力 | Token K 线现状 | 说明 |
|-------------|----------------|------|
| 内置 100+ 指标（MA/RSI/MACD/布林…） | ❌ | Charting Library 独有 |
| 指标搜索 / 收藏 | ❌ | |
| 多指标窗格 | ❌ | |
| **Volume** 指标 | 🟡 | 用量柱表达 **Token 消耗**，非成交手数 |
| Volume Profile / VWAP 等 | ❌ | |
| **Pine Script** 自定义 | ❌ | |
| 我们可定义的「业务指标」 | 🟡 | **速率 /分**、热点占比、会话累计（侧栏/API） |

### 2.6 绘图工具（Drawings）

| TV 官方能力 | Token K 线现状 | 说明 |
|-------------|----------------|------|
| 趋势线 / 水平线 / 通道 / 斐波那契等 **60+** | ❌ 仅装饰性图标 | Charting Library 绘图栈 **未接** |
| 图形持久化 / 分享 | ❌ | |
| 磁铁吸附到 K 线高低收 | 🟡 | 十字磁吸有；**画线无** |

### 2.7 布局与 UI Chrome

| TV 官方能力 | Token K 线现状 | 说明 |
|-------------|----------------|------|
| 多图布局（2×2 等） | ❌ | 单主图 + 量 |
| 全屏 / 截图 | ❌ | |
| 模板保存 / 加载布局 | ❌ | |
| 左侧完整绘图工具栏 | 🟡 | 极简 2 按钮 |
| 顶部品种搜索 | 🟡 | **观察列表** 点选 11 智能体 |
| 右侧 DOM / 详情 | 🟡 | **市场/十字线侧栏** |
| 底部时间轴控制 | ✅ | |
| macOS 交通灯 / 暗色 | 🟡 | 样式仿 TV，非官方皮肤 |

### 2.8 数据与品种

| TV 官方能力 | Token K 线现状 | 说明 |
|-------------|----------------|------|
| Symbol Search 全市场 | ➖ | **Canonical 11** 固定表 |
| 实时报价推送 | 🟡 | **5s 轮询** `/api/kline` + `/api/summary` |
| 历史深度 / 复权 | ➖ | SQLite `usage_snapshots` |
| Compare 叠加第二品种 | ❌ | |
| **会话从零** | ✅ | `SessionBaseline` + 归零 API **TV 无此概念** |

### 2.9 警报与交易

| TV 官方能力 | Token K 线现状 | 说明 |
|-------------|----------------|------|
| 图表警报（价穿越等） | ❌ | 可未来做「Token 速率阈值」 |
| 从图表下单 | ➖ 不适用 | |
| Broker 集成 | ➖ | |

### 2.10 开放与扩展

| TV 官方能力 | Token K 线现状 | 说明 |
|-------------|----------------|------|
| Charting Library Datafeed API | 🟡 | 自研 **`/api/kline`** JSON |
| Widget 嵌入 | 🟡 | 单页 `8092` |
| LW **Plugins / Custom Series** | ❌ | 未用 v4 插件体系 |
| 本地化 | 🟡 | UI 中文；LW 轴英文格式可配 |

---

## 3. 表 B — Lightweight Charts 官方能力 vs 我们

| LW 文档能力 | Token K 线 | 备注 |
|-------------|------------|------|
| `LineSeries` | 🟡 | 用 **Area** 代替折线 |
| `AreaSeries` | ✅ 主图累计 | |
| `CandlestickSeries` | ❌ v4.1 已移除主图 K | 可恢复为辅助 |
| `HistogramSeries` | ✅ 量柱 | |
| `BarSeries` / `BaselineSeries` | ❌ | |
| 双价格轴 / `priceScaleId` | 🟡 | 主图右轴 + 量柱独立 `''` scale |
| `timeScale.fitContent` / `scrollToRealTime` | ✅ | |
| Crosshair 模式 | ✅ | |
| `handleScroll` / `handleScale` | ✅ | |
| `createChart` 主题 layout | ✅ `#131722` | |
| 系列 `update()` 流式追加 | 🟡 | 前端 **5s 全量 setData** | 可优化为 `update` 降抖 |
| Watermark | ❌ | |
| 自定义 formatter | 🟡 | JS `fmt` K/M；轴用 LW 默认 |
| 移动端触摸 | ✅ 选项已开 | |
| **指标 / 绘图 / Pine** | ❌ | **不在 LW 范围** |

---

## 4. Token 业务字段 vs TV 行情字段（语义对照）

| TV 行情概念 | 本仪表盘字段 | 对齐情况 |
|-------------|--------------|----------|
| 价格（最新价） | `cum_line[].cum` / 列表 `total_tokens` | ✅ 会话累计 |
| 成交量 | `candles[].v` | ✅ **周期实时消耗**（用户已确认） |
| 开高低收 | `candles.o/h/l/c` | 🟡 **桶内累计** 起止区间，非价格波动 |
| 涨跌额 | 观察列表列 | 🟡 最近 **两桶消耗差** |
| 涨跌幅 % | ❌ | 未做 |
| 换手率 / 额 | ➖ | |
| 市值 | ➖ | 可用 **全市场会话总 Token** 近似 |

---

## 5. 差距汇总（优先级建议）

### 5.1 在 **不升级 Charting Library** 前提下，LW 可继续补

| 优先级 | 功能 | 工作量 |
|--------|------|--------|
| P0 | 系列 `update()` 增量刷新 | 小 |
| P1 | 主图切换 Line / Area / 累计阶梯 K | 小 |
| P1 | 轴 `localization` 中文 + K/M | 小 |
| P2 | 双轴叠加「速率」`LineSeries` | 中 |
| P2 | 水印 / 品牌 | 小 |
| P2 | 键盘快捷键（R 重置、+/−） | 小 |
| P3 | `BaselineSeries` 显示相对基线偏离 | 中 |

### 5.2 必须 **Charting Library 授权** 才有

- 完整 **指标库**、**斐波那契/通道** 等绘图  
- **多图布局**、模板、Replay  
- **Pine**、官方 **Symbol Compare** UI  

### 5.3 Token 专属（TV 本来就没有）

| 功能 | 状态 |
|------|------|
| 11 智能体 Canonical 表 | ✅ |
| 会话基线 / 归零 | ✅ |
| 热点 mover / 全市场速率 | ✅ |
| Input/Output Token 分拆 K 线 | ❌ 待采集分项 |
| Token 阈值警报 | ❌ |

---

## 6. 一句话结论

- **我们 = Lightweight Charts 级「量价图」+ Token 会话语义**；约覆盖 **完整 TV Supercharts 功能的 15%～20%**（交互内核有，指标/绘图/布局/回放/警报几乎无）。  
- **与爸爸确认的语义**已落地：**主图累计、量柱实时消耗**；与 TV 的缺口主要在 **指标与绘图**，不在「有没有 K 线引擎」。  
- 若要 **像素级 Supercharts + 95 种绘图**，需单独立项接 **Charting Library** 与 **Datafeed 适配器**（把 `/api/kline` 映射为 TV UDF）。  
- **2026-06-21 已立项**：Go **`/udf/*`** + `charting.html` — 见 `references/CHARTING-LIBRARY-UDF-PROJECT.md`（仍需您放置授权 `charting_library` 包）。

---

## 7. 相关文件

| 文件 | 用途 |
|------|------|
| `static/index.html` | v4.1 UI |
| `candles.go` | `cum_line` + `candles` 聚合 |
| `references/TRADINGVIEW-CHART-SPEC.md` | 布局与 API 简表 |
| `versions.json` | 版本登记 |

**官方文档入口（查阅用）**

- Advanced Charts Key Features: https://www.tradingview.com/charting-library-docs/latest/getting_started/Key-Features/
- Lightweight Charts: https://tradingview.github.io/lightweight-charts/docs