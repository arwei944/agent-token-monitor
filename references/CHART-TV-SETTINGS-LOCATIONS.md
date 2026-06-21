# TradingView 图表内「设置」入口（共 6 处）

中间主图区域由 Charting Library 渲染，以下入口的文案通过 `locale: zh` + `custom_translate_function` + iframe DOM 补丁尽量中文化。

| # | 位置 | 典型英文 | 说明 |
|---|------|----------|------|
| 1 | **顶栏右侧齿轮** | Chart settings / Settings | 整图外观：背景、网格、十字线、刻度、水印 |
| 2 | **指标图例行齿轮** | Settings / Style / Inputs | 单个指标（含 Token消耗/Volume）参数与样式 |
| 3 | **图表空白处右键** | Properties / Settings | 快捷属性、重置、复制 |
| 4 | **右侧价格轴右键** | Scale / Auto / Log | 价格轴刻度、对数、锁定 |
| 5 | **底部时间轴右键** | Time scale | 时间轴、会话分隔 |
| 6 | **画线工具选中后** | Drawing properties | 线条颜色、粗细、坐标 |

侧栏 Mac 极简控件（主题、会话归零、重载）已在 `charting.html` 内为中文。