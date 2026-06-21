# TradingView Supercharts 对标要点（Token 监控仪表盘）

> 用于 `agent-token-monitor/static/index.html` 的像素与交互参考。数据源为会话 Token 消耗 K 线，非行情。

## 布局（四边工具条）

| 区域 | TV 标准 | 本实现 |
|------|---------|--------|
| 主图（价格轴） | 价格 | **会话累计 Token**（`cum_line` 每 5s 一点；`candles.o/h/l/c` 为桶内累计起止高低） |
| 成交量 | 成交量 | **`candles.v`** = 该周期 **实时消耗**（桶内快照差分之和） |
| 左栏 | 绘图工具（光标、趋势线等） | 48px 图标栏：十字、点、趋势线、水平线、重置缩放 |
| 右栏 | 价格刻度 + 最新价标签 | 主图/成交量右侧刻度、最新价虚线 |
| 底栏 | 时间刻度 + 缩放/滚动按钮 | 时间轴、◀ ▶ ⟲ 缩放 |

## 画布

- 背景 `#131722`，网格 `#363a45`（水平+垂直）
- 涨跌 `#26a69a` / `#ef5350`，成交量半透明同色
- K 线：影线 1px，实体可空心（跌可描边）
- **磁吸十字**：`vertLine` + `horzLine`，OHLC 随悬停 K 更新（非仅最后一根）

## 交互（Lightweight Charts / TV 文档对齐）

- 滚轮：缩放可见 K 根数
- 拖拽：平移时间轴
- Shift+拖拽：框选放大（可选）
- 双击图表：重置视图
- 控制条：放大/缩小/滚到最新

## API

- `GET /api/kline?interval=&minutes=`
- `GET /api/summary`（会话从零 `session.baseline_at`）
- `POST /api/baseline/reset`

## 版本

- UI：`4.1.0-累计曲线+消耗量柱`
- 对比清单：`references/TV-vs-Token-KLINE-COMPARE.md`