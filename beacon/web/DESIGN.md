# Beacon 控制台设计规范

> 本文件是 `beacon/web` 的页面设计权威，只承载控制台专属规范。跨端原则、品牌关系、token 治理、通用状态与验收流程见 [根设计规范](../../DESIGN.md)。
>
> 可视化载体是控制台设计稿（在本仓库之外维护，不随本仓库分发）。稿件承载「长什么样」，本文件承载「为什么这样」「哪些不可变」；实现是否已落地以代码与 [模块实现文档](../../.docs/modules/beacon-web.md) 为准。
>
> 领域数据的判定、权限、安全与生命周期约束见 [`.specs/domain/`](../../.specs/domain/)；本文件只规定这些状态在界面上如何呈现和交互。

## 本文件导航

> 章节号沿用三份设计规范的全局编号，因此本文件编号不连续；未列出的编号属于根规范或官网规范。完整任务导航见根规范 §0。

| 章节 | 内容 |
|------|------|
| §3.1 | 控制台页面地图与稿件分组 |
| §4.1 | 控制台视觉基调 |
| §5.1 / §5.3.1 | 控制台 token 与排版映射 |
| §6 | 布局系统、顶栏、标题区、状态栏、内容区 |
| §7 | 监控工作区、图卡、空态与过期态 |
| §8 | 容器、镜像、网络工作区 |
| §9 | 设置工作区与告警配置 |
| §10 | 登录、改密、404、只读部署 |
| §11 | 弹层壳体、表单、按钮与危险操作 |
| §12 | 设计符号、组件基线与控制台状态模型 |
| §14.1 / §15.1 / §16.1 | 控制台文案、无障碍响应式与验收 |

## 3. 页面地图

### 3.1 控制台（控制台设计稿，42 页）

稿件以 **Group 索引页** 组织：每个 Group 页是「分组标题 + 描述 + 子页清单」的目录页，本身不是产品页面。

| Group | 页 | 覆盖的界面 |
|-------|----|-----------|
| 监控 | `Group · 监控` → `Monitor`、`Monitor · 空状态`、`Monitor · 数据过期`、`Monitor · 只读部署` | 主机 6 图 + 容器 2 图的趋势工作区；无 Agent 引导；上报中断的过期态；只读部署的常驻警示条 |
| 容器 | `Group · 容器` → `Container Center`、`Container · 无 Agent 空态` | 容器 / 镜像 / 网络三 Tab 工作区；未接入 Agent 的分段空态 |
| 设置 | `Group · 设置` → `Settings Page`、`Settings · 探针管理`、`Settings · 用户管理`、`Settings · 角色管理`、`Settings · 接口管理`、`Settings · 审计日志` | 告警阈值与通道、Docker 镜像仓库、已安装探针清单、账户与角色、接口清单、审计日志 |
| 认证与异常态 | `Group · 认证与异常态` → `Login`、`Change Password`、`404` | 登录、强制改密、兜底错误页 |
| 弹层 | `Group · 弹层 · Modal / Drawer` → 19 个弹层页 | 安装/升级 Agent、容器增删改、镜像拉取/导入/清理、网络新建、镜像仓库、告警邮箱/阈值/标题、用户增改、改密、新建角色 |
| 组件基线 | `Group · 组件基线` → `Components Showcase`、`Navbar · 顶部栏下拉` | 组件几何基线；顶栏展开态 |

## 4. 视觉基调

### 4.1 控制台

冷静、克制、密度优先。主色是低饱和青绿（`accent-primary`），界面几乎无装饰性图形，靠 1px 边框和表面层级差分区。留白集中在区块之间而非区块内部，不使用装饰性渐变。**唯一例外是登录页左栏的品牌面板**：它承载品牌渐变色块与两处装饰圆形（`accent-primary` / `accent-primary-bright`），文案为浅色（见 §10.1）。

## 5. Token 体系

### 5.1 控制台 token（54 个，控制台设计稿）

命名规则：`<族>-<语义>`，族为 `surface / foreground / border / accent / chart / font / spacing / radius / brand / overlay / shadow`。

**表面与前景**

| Token | light | dark | 语义 |
|-------|-------|------|------|
| `surface-primary` | `#FFFFFF` | `#0D0D0E` | 页面底色、弹层外的卡片区 |
| `surface-elevated` | `#FFFFFF` | `#131316` | 顶栏、Modal/Drawer 壳体 |
| `surface-card` | `#F8FAFC` | `#131316` | 卡片、表格容器、图标按钮底 |
| `surface-secondary` | `#F1F5F9` | `#1C1C20` | 表头、状态栏底、分组容器 |
| `surface-inset` | `#FFFFFF` | `#1C1C20` | 输入框内陷面、图区内衬、chip 底 |
| `foreground-primary` | `#0F172A` | `#F8FAFC` | 标题与主文本 |
| `foreground-secondary` | `#475569` | `#CBD5E1` | 次级说明、表头文字 |
| `foreground-muted` | `#7C8CA3` | `#94A3B8` | 弱化说明、轴标签、分隔符 `·` |
| `foreground-placeholder` | `#94A3B8` | `#7C8CA3` | 占位符、禁用按钮文字 |
| `foreground-on-accent` | `#FFFFFF` | `#0F172A` | 主色实心面上的文字 |

**边框与遮罩**

| Token | light | dark | 语义 |
|-------|-------|------|------|
| `border-primary` | `#E2E8F0` | `#27272A` | 控件描边（输入框、按钮、表格线） |
| `border-subtle` | `#EEF2F6` | `#1E293B` | 卡片分隔、区块边界 |
| `overlay-scrim` | `#0F172A66` | `#000000B3` | Modal/Drawer 遮罩 |

**阴影（只 token 化颜色）**

| Token | light | dark | 用途 |
|-------|-------|------|------|
| `shadow-strong` | `#00000066` | `#00000066` | Modal / Drawer 壳体与浮起面板（稿 22 处） |
| `shadow-medium` | `#0F172A26` | `#0F172A26` | 顶栏下拉菜单、强制改密页与改密抽屉的侧向投影（稿 4 处） |
| `shadow-soft` | `#0F172A1A` | `#0F172A1A` | 轻量卡片与按钮投影（稿 404 卡；实现 404 主按钮） |
| `shadow-ambient` | `#0F172A0A` | `#00000000` | 面板环境阴影：实现 `--am-shadow-subtle` 的色，稿面未消费 |
| `shadow-float` | `#0F172A14` | `#00000047` | 浮起面板阴影：实现 `--am-shadow-raised` 的色，稿面未消费 |

阴影的 offset / blur 是**组件级几何量**，按 §11.1、§12.2 登记，不拆全局档位；色值必须取本表 token，稿面与实现都不得再写阴影字面色。实现侧组合阴影 `--am-shadow-subtle`（`0 1px 2px`）与 `--am-shadow-raised`（light `0 10px 28px` / dark `0 12px 32px`）引用 `shadow-ambient` / `shadow-float`。`shadow-strong` / `shadow-medium` / `shadow-soft` 明暗同值（沿用现有 alpha），调整暗色阴影需视觉验收。

**状态色（每色两档：实心 / soft 底；弱化说明不新增色 token，一律取 `foreground-muted`）**

| 语义 | 实心 | soft 底 | 用途 |
|------|------|---------|------|
| 主色 | `accent-primary` `#0A7C79` / `#0FC6C2` | `accent-primary-soft` `#E4F6F6` / `#0F3A39` | 主按钮、激活导航、eyebrow、CPU 指标 |
| 成功 | `accent-success` `#047857` / `#34D399` | `accent-success-soft` `#ECFDF5` / `#052E24` | 运行中、已启用、正常状态 |
| 警告 | `accent-warning` `#B45309` / `#FBBF24` | `accent-warning-soft` `#FFFBEB` / `#3A2E10` | 数据过期、内存越线、虚悬镜像 |
| 危险 | `accent-danger` `#DC2626` / `#EF4444` | `accent-danger-soft` `#FEF2F2` / `#3B1416` | 已停止、删除操作、校验失败 |
| 品牌深色 | `brand-deep` `#0F3A39` / `#0B3B3A` | — | 登录页左栏品牌面板的渐变深端 |

另有 `accent-primary-hover`（`#0C918D` / `#3DD2CF`）与 `accent-primary-bright`（`#7FC9C6` / `#5FE0DD`）用于 hover 与强强调；`accent-primary-bright` 用于登录页左栏的下左装饰圆形（§10.1）。

**图表序列色**

| Token | light | dark | 绑定指标 |
|-------|-------|------|---------|
| `chart-1` | `#0A7C79` | `#0FC6C2` | CPU（与主色同源） |
| `chart-2` | `#4FB8B4` | `#5FE0DD` | 网络连接数的 ESTABLISHED 序列；容量卡多设备时按序循环 |
| `chart-3` | `#7C5CE0` | `#A78BFA` | 网络流量（紫，唯一与主色不同族） |
| `chart-4` | `#B45309` | `#FBBF24` | 网络连接数的连接总数序列；告警线 / 阈值 |
| `chart-5` | `#047857` | `#34D399` | 成功态曲线 |
| `chart-6` | `#E11D48` | `#FB7185` | 危险态曲线 |
| `chart-3-soft` | `#F1ECFE` | `#2B2140` | 网络类卡片的图标底 |

**排版、间距与圆角**

| Token | 取值 | 用途 |
|-------|------|------|
| `font-sans` | Inter | 界面正文字体 |
| `font-mono` | Geist Mono | 指标值、ID、时间戳、镜像 Tag、大小、版本号 |
| `font-size-xs` | 11px | 时间戳、轴标签、辅助说明 |
| `font-size-sm` | 13px | 控件正文、按钮、表单标签、设置列表表头 |
| `font-size-md` | 14px | 正文、卡片标题 |
| `font-size-lg` | 18px | 品牌字标、空态标题 |
| `font-size-xl` | 24px | 区块标题 |
| `font-size-2xl` | 32px | 工作区主标题与 KPI 大数字 |
| `spacing-xs` | 4px | 图标与文字、标签内间距 |
| `spacing-sm` | 8px | 控件内边距、标签间距 |
| `spacing-md` | 16px | 卡片内边距、弹层主体内边距 |
| `spacing-lg` | 24px | 区块间距、弹层头部与底部内边距 |
| `spacing-xl` | 32px | 页面主区内边距 |
| `radius-xs` | 4px | 小徽标与页码 |
| `radius-sm` | 6px | 输入框、按钮 |
| `radius-md` | 8px | 卡片、弹层壳体 |
| `radius-lg` | 10px | 登录卡、预览卡 |
| `radius-pill` | 999px | 顶栏语言 / 主题图标按钮 |

**字体载荷边界**：`font-sans` = Inter、`font-mono` = Geist Mono 为首选，未安装时回退系统无衬线 / 等宽字体；优先级语义见根规范 §5.3 第 7 条。

**预留 token**：控制台没有闲置 token。四个 token 无稿面落点但有实现消费——`accent-primary-hover`（按钮 / 导航 / 链接 hover，见 §12.3）、`chart-6`（容器序列色第 6 档，容器数超过 6 时才会绘出）、`shadow-ambient` 与 `shadow-float`（实现组合阴影 `--am-shadow-subtle` / `--am-shadow-raised` 的色，见上表）；其余 50 个 token 在稿面均有引用。

### 5.3.1 控制台排版映射

- 字号承载层级：`2xl` 只用于页面主标题与 KPI 大数字；`xl` 用于区块标题；`md` 用于卡片标题与正文；`sm` 是控件文字与设置列表表头的默认档；`xs` 覆盖时间戳、辅助说明与标签。
- 同一行内的元信息用 `·`（`foreground-muted`）分隔，不使用竖线或空格。

## 6. 控制台布局系统

所有工作区页共用同一套骨架：**顶栏 / 内容区 / 底部状态栏**。画布基准宽 1440px。

### 6.1 顶栏（高 56）

从左到右固定顺序：

| 序 | 元素 | 规格 |
|----|------|------|
| 1 | 品牌 | 28×28 品牌图片（`object-fit: contain`）+ 「Beacon」`font-size-lg` 700 |
| 2 | 主导航 | `BeaconNavItem` 三项：Monitor(activity) / Container(package) / Settings(settings) |
| 3 | Agent 选择器 | 220×32，`surface-inset` + `border-primary` + `radius-sm`；左 server 图标 + hostname + chevron-down |
| 4 | Beacon 版本提示 | circle-arrow-up 图标常驻；无新版本时置灰不可点，检测到新版本时用 `accent-primary-soft` 底 + `accent-primary` 图标与文字「有新版本」，点击弹层只读展示当前版本 / 最新版本与手动升级说明 |
| 5 | 安装 Agent | primary 按钮（`accent-primary`），download 图标 |
| 6 | 语言切换 | 32×32 圆形图标按钮（`languages` 图标 14，`radius-pill`） |
| 7 | 主题切换 | 32×32 圆形图标按钮（`moon` / `sun` 图标 14，`radius-pill`） |
| 8 | 账户 | 30×30 主色圆形头像 + 用户名 |

顶栏底色 `surface-elevated`，仅底部 1px `border-subtle`，左右内边距 24（`spacing-lg`）。

**导航状态**：`BeaconNavItemActive` = 主色实心胶囊 + `foreground-on-accent` 文字（600）；`BeaconNavItem` = 无底色 + `foreground-muted` 文字（500）。图标 15px，间距 6，内边距 8/12，`radius-sm`。

### 6.2 标题区

四个区块：eyebrow → 主标题 → 副标题 → 右侧元信息。

- **eyebrow**：`font-size-xs` 700、`accent-primary`、`letterSpacing: 2`、全大写英文。控制台只有 eyebrow 带字距，正文、表格、数据与说明文字一律不加字距（口径见根规范 §5.3 第 8 条）。每个工作区一个：监控 `OBSERVABILITY`、容器 `RUNTIME`、设置 `CONFIGURATION`、顶栏专项 `NAVIGATION`。这是控制台唯一的英文装饰性元素，用于区分工作区。
- **主标题**：`font-size-2xl` 700。
- **副标题**：`font-size-sm`、`foreground-muted`、`lineHeight` 1.55、限宽 620。
- **右侧元信息**：mono 小字标签，`surface-inset` 底 + `border-primary` + `radius-sm`，内边距 4/10。

### 6.3 底部状态栏

`surface-secondary` 底 + 顶部 1px `border-primary`，内边距 12/24。

- 左组（4 项）：主机 / 系统 / 内核 / OS
- 中位独立项（1 项）：运行时间（左右两组之间居中，不归属任何一组）
- 右组（4 项）：Docker / API / OS / Beacon 版本

两个「OS」是有意设计：左组 OS 是主机系统，右组 OS 是 Docker Engine 平台，数据源不同。

右组末项是 Beacon 服务端版本：`label` 固定「Beacon」，`value` 为服务端构建版本（如 `v3.0.15`），构建期未注入版本时显示 `dev`。该项固定在状态栏最右端，与同组其他项一样以「·」分隔，不与主机侧信息混排。

每项为 `BeaconStatusItem`：`label` 11px `foreground-secondary` + `value` 11px 500 `font-mono`。

顶栏浮于内容面之上、状态栏沉于内容面之下。

### 6.4 内容区

内容区左右内边距 `spacing-lg`（24），区块间距 `spacing-lg`。页面结构固定为「标题区 → 工具区 → 主体区 → 分页/尾部」。

## 7. 监控工作区

**意图**：一页回答「这台主机现在健康吗」。主机与容器两组趋势并列，采样口径、刷新节奏、Agent 选择器共用同一套上下文。

### 7.1 主机监控（6 张图卡）

| 卡片 | 标题 | 指标值示例 | 语义色 |
|------|------|-----------|--------|
| 1 | CPU 使用率 | `当前 23.5% · 12 核` | `accent-primary` |
| 2 | 内存使用率 | `3.2 GB / 7.8 GB · 72.1%` | `accent-warning` |
| 3 | 磁盘 IO | `读 5.6 / 写 2.1 MB/s` | `accent-success` |
| 4 | 网络流量 | `接收 1.2 MB/s · 发送 3.4 MB/s` | `chart-3` |
| 5 | 磁盘容量 | `45.1 GB / 66.0 GB · 68.4%` | `accent-warning` |
| 6 | 网络连接数 | `总数 52 · ESTABLISHED 31` | `chart-3` |

**布局**：六张卡按 2 列 3 行排布——CPU / 内存为第 1 行，磁盘 IO / 网络为第 2 行，**磁盘容量与网络连接数为第 3 行并排**；两张卡停在半宽后仍能表达趋势，页面底部不留白。

**磁盘容量卡**：指标行成 `已用 / 总容量 · 最高 X%`，绝对值取各块磁盘的已用与总容量逐盘合计（TB / GB / MB 自适应，MB 起一位小数），X 取所有磁盘中最高的一块。任一设备缺有效总容量时不合计，退回 `最高 X% · N 块磁盘`；完全没有容量数据时整行为 `-`。曲线仍按 0–100% 绘制，每块磁盘一条序列；tooltip 只在最新采样点追加该设备的绝对用量，历史点不复用最新快照。

**网络连接数卡**：指标行成 `总数 X · ESTABLISHED Y`，纵轴为整数刻度且不固定上界。数据源同时给出查询窗口外的最新采样与独立的新鲜度判定；窗口无点时仍保留最后值，旧版 Agent 未上报时整行为 `-`，过期态显示「未采集」，不伪造过期时长。

**图卡几何**

- 外框：`surface-card` 底 + `border-subtle` + `radius-md` + 内边距 24，高度由内容自适应。
- 标题行：28×28 soft 色图标块 + 标题（14/600）+ 指标值（mono 13/600，语义色）+ 过期标签；标题与指标值上下堆叠（标题在上、gap 4），空间不足时换行。
- 图区内衬：`surface-inset` + `border-subtle` + `radius-sm`，高度统一为 `clamp(240px, 28vh, 320px)`，确保短屏仍可读、长屏不无限拉伸；图例、绘图区与轴标签由该高度内部分配。稿面按该表达式的**下界 240** 静态呈现（内衬上下各 16、图例 18、绘图区 161、时间轴 15、图例行与绘图区之间 12、绘图区与时间轴之间 6）。
- 绘图区宽度不固定：随卡片宽度与纵轴列宽伸缩（稿面 520–566：主机百分比 / 连接数卡 552、带单位的速率与容量卡 520、容器卡 566）。曲线路径与纵轴刻度列随绘图区宽度同步伸缩，稿面路径的 `viewBox` 与绘图区实际尺寸一致。

**图内构成**

- 左列纵轴刻度：右对齐，11px mono muted；百分比卡与连接数卡 6 / 5 档，速率卡 6–8 档并带单位后缀。带单位后缀的刻度列按内容取宽（稿面 76），无后缀列取 44。
- 绘图区：横向网格线 1px `border-primary`，条数与刻度一致。
- 底部时间轴标签：按时间等距分布，数量随图宽自适应（稿面 10 个采样点）。
- 曲线：单条平滑折线（单调三次插值、无数据点符号），线宽 2px（容器卡 1.5px），线色取该卡语义色（CPU `chart-1` / 内存 `accent-warning` / 磁盘 `chart-1` 读 + `chart-5` 写 / 网络 `chart-1` 收 + `chart-5` 发）。
- 双序列与多序列：磁盘与网络为双序列叠加；磁盘容量每设备一条序列，序列色自 `chart-1` 起按设备顺序循环取用（设备多于 6 块时复用色板）；网络连接数为「连接总数 / ESTABLISHED」双序列，线色分别取 `chart-4`（总数，水位）与 `chart-2`（ESTABLISHED，活跃部分）。

**图例与序列对应**

- 主机卡图例由绘图区右上方渲染，图例项与折线一一对应（图例名 = 序列名、图例色 = 序列色）；容器卡不使用绘图区图例，改由卡内 chip 区承担（§7.2）。
- 序列色一律从 `chart-1`–`chart-6` token 解析、不写死色值。
- 序列名：多磁盘 / 多网卡时补设备标识（如 `disk0 读`），单设备时用「读 / 写」「接收 / 发送」；磁盘容量卡图例直接用设备名，不补读写后缀；网络连接数用「连接总数 / ESTABLISHED」。
- 图例文字色取 `foreground-secondary`，暗色主题下同样可读。

**指标值口径**

- 指标值按「当前值 + 上下文」成文：CPU `当前 X% · N 核`、内存 `used / total · percent`、磁盘 `读 r / 写 w`、网络 `接收 r · 发送 w`、容量 `used / total · 最高 X%`、连接数 `总数 X · ESTABLISHED Y`。
- CPU 核数缺失（历史数据或采集失败）时只渲染 `当前 X%`，不补占位。

### 7.2 容器监控（2 张图卡）

容器 CPU 使用率 / 内存使用率。与主机卡同外框（`surface-card` 底 + `border-subtle` + `radius-md` + 内边距 24），高度由内容自适应；两卡在宽屏并排，窄屏保持同一版面并允许页面横向滚动。

**图卡几何**

- 标题行：28×28 soft 色图标块 + 标题（14/600；CPU `accent-primary` / 内存 `accent-warning`），左对齐紧邻（间距 8），无副标题行。
- 图例 chip 区（标题行下方）：每 chip = 7×7 序列色圆点 + 容器名（11px `foreground-secondary`）+ 百分比（11px mono `foreground-secondary`）；容器名在一张卡内唯一（同名只出现一次，不做重复条目），按 flex 自动换行且**左对齐紧密排列（不 `space-between` 拉伸）**，单项限宽 180 避免长名称撑破，行间距 `spacing-xs`、列间距 `spacing-md`，区高上限 72，超出后纵向滚动。
- chip 交互：chip 是可点击的显隐开关（`aria-pressed` 表示当前可见），点击隐藏或恢复对应容器曲线；隐藏态 chip 整体降至 45% 透明度，容器名与百分比保留，键盘 Enter / Space 与点击等价。轮询与时间密度变化保留当前开关；切换 Agent 或窗口无数据时恢复全部可见。
- 图表区内衬：与主机卡复用同一 `clamp(240px, 28vh, 320px)` 高度（稿面同样取下界 240）；左上角图内名（14/600 `foreground-primary`，「CPU」/「内存」），左侧纵轴刻度（11px mono muted，右对齐；CPU 为百分比刻度且带 ` %` 后缀，上界随数据自适应、不固定 0–100；内存按字节后缀），刻度档数随图高自适应（稿面 7 档），绘图区填充剩余高度（横向网格线 1px `border-primary`，条数与刻度一致），底部为时间轴标签；绘图区内建图例关闭，图例职责由卡内 chip 区承担。

**序列表达**

- 每个容器一条平滑折线（单调三次插值、无数据点符号），序列色按 `chart-1`–`chart-6` 循环取用（容器数超过 6 时复用色板）。
- 图例 chip 的圆点色与折线色一一对应。
- chip 控制对应序列的显隐：隐藏只改变可见性，不删除序列数据，也不影响另一张图卡。

**图例百分比口径**：chip 上的百分比必须是 0–100 的使用率（CPU 取容器 CPU 百分比，内存取容器内存百分比），不得直接渲染字节数等非百分比原始值。纵轴与 chip 的数值同为百分比；CPU 卡纵轴带 ` %` 后缀且上界自适应数据（不固定 0–100），内存卡纵轴按字节（`formatBytes`，两位小数）。

### 7.3 Agent 上下文条

每个分组（主机监控 / 容器监控）顶部一行：`Agent 切换器`（高 32，与顶栏选择器同高，`surface-inset` + `border-primary` + `radius-sm`）+ 绿色状态点 + 「实时」 + `·` + 「最后更新 10:24:08」+ `·` + 「时间密度：」+ 「10分钟」下拉。**状态、时间戳、密度三者的呈现方式必须在两分组间完全一致**。分组数据过期时状态点与文案改用 `accent-warning`「数据过期」，不得继续显示「实时」（[monitoring-platform I002](../../.specs/domain/monitoring-platform.md)）。

### 7.4 空状态（`Monitor · 空状态`）

标题「暂无可用 Agent」+ 说明「在目标主机执行安装命令接入 collia Agent，连接成功后会自动展示当前节点的监控数据。」+ 两个主按钮「安装 Agent」「刷新」。状态插图 `server-off` 48（`foreground-muted`，与 404 的 72 同属状态插图档）。

规则：**空态不展示任何指标骨架**，不给用户「有数据但没画出来」的错觉；必须给出可执行的接入入口 + 刷新入口。

### 7.5 数据过期（`Monitor · 数据过期`）

Agent 上报中断后的**独立态**，不是错误态：趋势图让位给「警示条 + KPI 大数字 + 采样明细」，KPI 保留最后一次采样值。过期判定与新鲜度语义见 [monitoring-platform I002](../../.specs/domain/monitoring-platform.md)，界面不得把请求失败当作过期。

- **中断时长**：按最后一次采样时间实时计算（<60 秒按秒、<60 分钟按分钟、更长按「N 小时 M 分钟」）。
- 顶部警示条：`accent-warning-soft` 底 + `accent-warning` 文案「Agent 上报已中断 12 分钟」+ `·` + 「最后一次采样 2026-09-14 10:24:08」+ muted「数据恢复后自动续传，无需手动刷新」。
- KPI 卡（5 张，`surface-card` + `border-subtle` + `radius-md` + 内边距 24）：标题（13/600）+「数据过期」徽标（`accent-warning` + `accent-warning-soft` + `radius-xs`）+「最后采样 10:24:08」→ 2xl 大数字 → 11px muted 脚注。**标题行在 5 列窄卡内允许换行**：标题与徽标不可压缩，采样时间占据剩余宽度并自然折行（`width: fill_container` + `wrap: width`），不裁字、不省略。五张卡用 `repeat(auto-fit, minmax(min(180px, 100%), 1fr))` 排布；auto-fit 在窄于 180px 时不会横向溢出。脚注按卡成文：CPU「N 核 · 最近一次采样来自 HH:mm:ss」、内存「used / total · 采样停在上报中断前」、磁盘「占用最高那块设备名 · 数据过期期间不再判断告警阈值」、网络「eth · 收/发采样均停在上报中断前」、TCP 连接数「ESTABLISHED · TIME_WAIT 分状态」；旧版 Agent 未上报连接数时显示「未采集」。
- 「采样明细」表（列：指标 / 最后采样值 150 / 过期时长 120 / 状态 180；表头 `surface-secondary`，行 10/16 + 底部 `border-subtle`）：只列平台真实采集的指标——CPU 使用率、内存使用率、磁盘 IO、网络流量、TCP 连接数（总数 + ESTABLISHED）、磁盘使用率 6 行固定呈现，容器 CPU 使用率（各容器最后采样的平均值）与容器内存使用率（各容器合计）只在有容器采样时追加，合计 6–8 项；**不列未采集的主机负载**。表头摘要按实际行数成文（「共 N 项指标 · 全部过期」）。过期时长用 `accent-warning`，状态固定「等待 Agent 续传」；未采集的行不计算过期时长。
- **过期期间不呈现阈值告警结论**；恢复上报后趋势线自动续传（正常态下六张图卡的「数据过期」标签按同一新鲜度语义显示）。

## 8. 容器工作区

**意图**：以当前 Agent 的 Docker Engine 为唯一操作目标，完成容器 / 镜像 / 网络三类资源的管理。

### 8.1 页面结构

标题区（eyebrow `RUNTIME`）→ 右侧 3 个 mono 统计标签（容器 7 · 运行中 5 / 镜像 6 · 4.2 GB / 网络 6）+「刷新」→ 三 Tab → 工具栏 → 表格 → 分页。

Tab 变体：激活项 = `accent-primary` 600 文字，右侧 mono 计数；未激活 = `foreground-secondary` 500。

### 8.2 工具栏

左：主操作按钮（新建容器 / 拉取镜像，primary，h32，`radius-sm`）+ 搜索框（260×32，`surface-inset`）+ 筛选下拉（容器 Tab：状态 / 网络；镜像 Tab：使用中；网络 Tab：驱动）+「已选 N 项」+「批量操作」（无选中时为 `foreground-placeholder` 禁用态）。筛选值为「全部」时必须显示明确的全部态，不得露出「请选择」占位符。

### 8.3 表格规格

容器 `surface-card` + `radius-md`；表头 `surface-secondary` 高 44，文字 11/500 `foreground-secondary`（设置工作区五个列表页统一为 13/600 `foreground-primary`）；数据行 10/16（探针表 12/16）、行间 `border-subtle`，行底 `surface-primary`；名称列取 `foreground-primary` / 500，镜像 Tag 取 `accent-primary`；分页条高 48、`surface-card` 底、顶部 `border-subtle`，页码 28×24、当前页 `accent-primary` 实底 + 11/600 `foreground-on-accent`。

**容器表列宽**

| 列 | 宽 |
|----|----|
| 选择框 | 44 |
| 容器名称 | `min-width: 130`（弹性） |
| 镜像 | `min-width: 200`（弹性） |
| CPU | 80 |
| 内存 | 96 |
| 容器 IP | 120 |
| 端口 | 120 |
| 状态 | 110 |
| 启动时间 | 164 |
| 操作 | 164（固定右侧） |

容器名称与镜像列为弹性列，按 `min-width` 比例分摊剩余宽度，避免宽屏下仅容器名称一列被无限拉宽、挤压镜像和启动时间；状态与启动时间使用足够固定宽度，不截断标签和完整时间。

**镜像表列宽**：镜像名称 `min-width: 400`（弹性）/ 容器数量 `min-width: 96`（弹性）/ Tag `min-width: 110`（弹性）/ 创建时间 `min-width: 170`（弹性）/ 镜像大小 `min-width: 110`（弹性）/ 操作 120（固定右侧）；弹性列按 `min-width` 比例分摊剩余宽度。
**网络表列宽**：网络名称 `min-width: 280`（弹性）/ 驱动 100 / 子网 `min-width: 150`（弹性）/ 网关 `min-width: 150`（弹性）/ 创建时间 `min-width: 160`（弹性）/ 操作 120（固定右侧）；弹性列按 `min-width` 比例分摊剩余宽度。

### 8.4 状态与保护

- 状态标签：`运行中` = `accent-success`，`已停止` = `accent-danger`，Tag 值 = `accent-primary`，`受保护` = `foreground-muted`；标签统一 11px、`radius-sm`、无描边，`受保护` / `内置网络` 用 `surface-secondary` 底 chip。
- 受保护容器的操作列整体替换为「受保护」文本：启停、删除入口不渲染，名称列不重复标记，批量勾选不可选中；受保护范围与服务端强制约束见 [container-runtime IC006](../../.specs/domain/container-runtime.md)，界面隐藏入口不是唯一防线。删除镜像时，容器数量 > 0 的条目同样禁用删除。
- 操作列按状态给出不同动词：运行中给「停止」，已停止给「启动」，另有「更多」。

### 8.5 无 Agent 空态

三段各自渲染空态卡片与刷新入口，不做整页拦截——保持结构可预期，用户能看到「有哪些资源类别」。

## 9. 设置工作区

**意图**：一处收敛「告警怎么发、镜像怎么拉、谁能做什么、做过什么」。

### 9.1 分区

一级 Tab：设置（`config`）/ 探针管理（`probe`）/ 用户管理 / 角色管理 / 接口管理 / 审计日志；`config` Tab 内分**告警设置**与 **Docker 设置**两块。探针管理对所有用户可见（Agent 列表本身是只读资源），行内升级入口仍限管理员。

**稿页 ↔ 页面深链**：稿把设置拆成 6 个独立页，界面对应一个 `/setting` 路由 + query Tab 切换。二者的对应关系固定如下，改稿或加 Tab 时必须同步本表：

| 稿页 | 页面状态 | 深链 |
|------|----------|------|
| Settings（告警设置 + Docker 设置） | 一级 Tab `tab=config`（默认） | `/setting` |
| 探针管理 | 一级 Tab `tab=probe` | `/setting?tab=probe`（行内升级仅 `admin`） |
| 用户管理 | 一级 Tab `tab=users` | `/setting?tab=users`（仅 `admin`） |
| 角色管理 | 一级 Tab `tab=roles` | `/setting?tab=roles`（仅 `admin`） |
| 接口管理 | 一级 Tab `tab=apis` | `/setting?tab=apis`（仅 `admin`） |
| 审计日志 | 一级 Tab `tab=audit` | `/setting?tab=audit` |

**一级 Tab 共 6 项**，与稿完全对齐：`config` 与 `audit` 对全部登录用户可见；`users` / `roles` / `apis` 对管理员与 `readOnly` 会话可见（只读会话的写操作由服务端只读守卫拦截；匿名只读部署的 `/setting` 仍由路由守卫重定向到监控页），且**同处一级**——不把角色与接口藏进用户管理内部。权限判定与资源授权见 [monitoring-platform I009](../../.specs/domain/monitoring-platform.md)。

Tab 切换不整页刷新，标题区、eyebrow 与右侧 mono 标签（管理员及 `readOnly` 会话为 `Alerts · Docker · Probes · Users · Roles · APIs · Audit`，普通非管理员为 `Alerts · Docker · Probes · Audit`）保持不变。

一级 Tab 条为分段控件：条体 `surface-secondary` 底、`border-subtle` 描边、`radius-md`、内边距 4；每个 Tab **等宽**（`min-width: 96px`，内边距 7/14，选中态 `surface-card` 底 + `accent-primary` 文字 + `border-primary` 描边），条宽只由 Tab 数量决定（管理员 6 项约 606px、非管理员 3 项约 306px），左对齐，不随标签字数或选中状态抖动。`tab` 与 URL 双向同步，无权访问的 Tab 不渲染，深链带无权 Tab 时回落 `config`。五个列表页共用 `.am-setting-list` 纵向布局：表格直接置于区块内容区，探针 / 用户 / 角色三页 `max-height: 360px`（行少时按内容收缩、超出后表体滚动），接口管理与审计日志按工作区剩余高度撑满（最小 360px）以消除列表下方空白；弹性列用 `min-width` 撑满宽度，分页紧邻表格下方右对齐；用户管理的新建弹层由工具栏按钮触发。

标题区 eyebrow 为 `CONFIGURATION`，副标题「告警通道、Docker 镜像加速、账户权限与审计日志的统一配置入口。」（右侧 mono 标签沿用上一段统一口径，不在此重复）。

### 9.2 告警设置

| 卡片 | 内容 | 交互 |
|------|------|------|
| 告警阈值配置 | CPU / 内存 / 磁盘三条，各带「编辑」 | 打开对应阈值 Modal；保存反馈留在弹层内，成功后刷新当前值 |
| 告警消息标题 | 当前标题「Beacon 主机告警」 | 打开标题 Modal，≤128 字符、禁止换行 |
| 邮箱服务配置 | 服务器、端口、发信账号、密码（`••••` + 「已保存」）、收信账号、最近测试结果 | 「发信测试」按钮；请求期间显示 loading 并禁用重复提交 |
| 群机器人告警 | 钉钉 / 飞书 / 企业微信三个渠道：启用开关、Webhook（`access_token=••••` 遮罩展示）、加签 / 签名密钥、提醒范围、保存与测试 | 卡内顶部三渠道 Tab 切换，一次只渲染当前渠道面板以压缩卡片高度；Tab 项等宽 132px，选中态 `surface-card` 底 + `accent-primary` 文字；行右侧徽标展示该渠道已保存的启用状态，切换不触发保存，各渠道未保存的本地编辑互不影响 |

**告警设置页布局**：四张卡按单列网格逐行排布，每张卡独占一行（告警阈值配置 → 告警消息标题 → 邮箱服务配置 → 群机器人告警）。长邮箱、收信账号与凭据遮罩允许换行，不撑破卡片；群机器人面板底部操作区允许换行，避免窄列下按钮与测试结果重叠。

阈值判定语义见 [monitoring-platform I013](../../.specs/domain/monitoring-platform.md)。配置界面必须同时表达「连续时长 + 阈值」，禁止只写「超过阈值立即触发」；单通道测试失败不得清空其他通道的本地输入。

### 9.3 Docker 设置

镜像仓库配置卡：textarea 每行一个 URL。留空表示取消加速并恢复官方仓库；保存失败时**保留原有配置与本地输入**，并在弹层内提示原因。

### 9.4 五个列表页

五页共用审计日志的列表形态：表头 13/600 `foreground-primary`，表格 `border`（探针 / 用户 / 角色 `max-height: 360px`，接口管理与审计日志撑满剩余高度、最小 360px），主内容列用 `min-width` 吸收剩余宽度，操作列固定宽度贴右；数据列左对齐，创建时间与版本号用 mono。

| 页 | 列 | 备注 |
|----|----|------|
| 探针管理 | Agent 名称 / 状态 / 版本 / 操作 | 名称列主行为 Agent 名称、次行为 mono 的 `os/arch`；状态用 `BeaconStatusTagSuccess`（在线）/ `BeaconStatusTagDanger`（离线）；版本列为 mono 版本号，落后于最新版本时加「可升级」软标签（`accent-primary-soft` 底 + `accent-primary` 文字），与最新一致时标「最新」；操作列为 `circle-arrow-up` + 「升级」，仅管理员可见且离线时置灰（[agent-lifecycle-update IU007](../../.specs/domain/agent-lifecycle-update.md)）；工具条左侧为名称搜索与状态分段筛选（全部 / 在线 / 离线带计数），右侧为「共 N 个探针 · M 个在线」、自动更新开关（仅管理员；部署未启用时禁用）与刷新 |
| 用户管理 | 用户名 / 角色 / 状态 / 创建时间 / 操作 | 状态用 `BeaconStatusTagSuccess/Danger/Neutral`；分页「共 5 条 / 10 条/页」 |
| 角色管理 | 角色名 / 权限 / 状态 / 创建时间 | 权限列以**资源树**呈现（分组名 + 接口名），默认折叠为「N 个分组 · M 项权限」摘要并提供行内「展开 / 收起」，展开状态按角色独立维护，组内节点可继续折叠；无权限时显示「暂无权限」；角色选项按账户领域约束提供；区段页头右侧「新建角色」主按钮（`plus` 图标）打开 `Create Role Modal`，弹层内定义角色名与备注、按接口分组勾选可授权接口（带「已选 N / M」、「全选」「清空」）、状态默认启用 |
| 接口管理 | 接口名称 / URL / 请求方式 / 状态 / 操作 | URL 用 mono；请求方式用 tag（GET / POST）；操作列按状态显示「禁用 / 启用」，成功后刷新并提示、失败保留原状态，接口管理自身与「查询权限」由服务端拒绝禁用 |
| 审计日志 | ID / 用户 / Agent / 操作 / 操作时间 | 记录用户与 Agent 的关键操作；「共 128 条」为数量展示格式 |

**列宽（固定 / 弹性）**：探针 `320* / 140* / 240* / 170*`（四列均按 `min-width` 比例分摊剩余宽度）；用户 `44 / 160 / 260* / 120 / 200 / 220`；角色 `160 / 520* / 140 / 200`；接口 `180 / 420* / 140 / 140 / 140`；审计 `120 / 180 / 180 / 280* / 220`（`*` 为 `min-width` 弹性列）。探针、用户与审计页分页 `total, sizes, prev, pager, next`（无跳页框），探针页按筛选结果前端分页、筛选变化回到第一页。

## 10. 认证与异常态

### 10.1 登录（`Login`）

左右分栏，各 720 宽（1440 视口），不提供重排稿：低于 §15.1 声明的 1280 最小支持宽度时出现横向滚动。

- **左栏**：品牌面板，`accent-primary` → `brand-deep` 的 225° 线性渐变（稿面两端都取 token；实现侧首端用 `color-mix(accent-primary 40%, brand-deep)` 收敛对比度，保证两档主题下浅色文案可读），越界裁切两处装饰圆形：上右 `accent-primary` 420、下左 `accent-primary-bright` 300。内容上下分置（`space-between`，内边距 56）：顶部品牌行（32 品牌标图片 + 「Beacon」`font-size-xl`/700），底部居中文案（「面向 Server-Agent 的可观测性平台」`font-size-lg`/500 + 「实时监控 · 容器编排 · 安全隧道」`font-size-md`），文案用浅色（`#FFF` 与 72% 白），不使用 `foreground-*` 系列（它们随主题翻转，会在深色品牌面板上失效）。
- **右栏**：`surface-primary` 底，居中 400 宽卡片（`surface-card` + `border-subtle` + `radius-lg` + 内边距 32 + 区块间距 24，无投影）。卡片内自上而下：语言选择器（chip：`surface-inset` + `border-primary` + `radius-sm`，内边距 6/10，13px `foreground-secondary` + `chevron-down`）右对齐、标题「登录」`font-size-xl`/700 居中、用户名 / 密码两个输入框、主按钮「登 录」（`accent-primary` 实心、`radius-sm`、高 48、14px/600 `foreground-on-accent`）。
- **输入框**：字段容器自身承担描边——`surface-inset` 底 + `border-primary` 1px + `radius-sm` + 内边距 12/16，左侧 16px `foreground-muted` 图标（`user` / `lock`，必须 `currentColor`，不得写死颜色），占位符 14px `foreground-placeholder`；聚焦转为 `accent-primary` 描边 + 3px 主色光晕，校验失败转为 `accent-danger` 描边。密码框保留可见性切换。
- **校验与反馈**：登录只校验必填，密码策略由账户领域与服务端裁决（客户端不设长度门槛）；认证失败与网络异常给出可定位反馈，页面保持原状并结束提交态，不做二次跳转。

### 10.2 强制改密（`Change Password`）

独立页，居中卡片。字段：用户名（只读，填 `admin`）、原密码、新密码。

**硬约束：强制改密是独立整页，不是抽屉或可关闭弹层。** 页面居中 480 宽卡片，不含关闭按钮、取消按钮或遮罩；Esc 不离开当前页，浏览器返回由路由守卫拦回改密页。文案必须写明「首次登录或密码已过期」以及当前密码策略与修改成功后需重新登录；策略原文以 [account-administration IA006/RA004](../../.specs/domain/account-administration.md) 为准，界面不得自行放宽。

### 10.3 非强制改密（`Update Password Drawer`）

从顶栏账户菜单进入的 480 宽抽屉。与强制改密的区别：**有取消按钮、可关闭**。

### 10.4 404

**兜底路由渲染独立错误页，不套用工作区导航栏与状态栏。** `surface-primary` 整页居中一列（间距 8）：`file-question` 图标 72（`foreground-muted`；状态插图档）→ 「404!」（`font-size-2xl`/700）→ 说明句（`font-size-md`，`foreground-secondary`）→ 「返回首页」chip 主按钮（`accent-primary` + `radius-sm` + 内边距 8/16 + `arrow-left` 14 + 13/600 `foreground-on-accent` + 阴影 `0 6px 18px shadow-soft`），点击回到监控工作区。文案固定为页面未找到与返回首页，不使用插画与 emoji。

### 10.5 只读部署（`Monitor · 只读部署`）

只读部署开启时，整站在顶栏与内容区之间常驻一条警示条，页面内容照常可浏览，**所有写操作被禁用**：

- **警示条**：`fill_container` 整宽、内边距 6/24、`accent-warning-soft` 底 + 1px `color-mix(accent-warning 28%, transparent)` 下边框、文案居中、`font-size-xs`、字色 `accent-warning`，文案固定为「当前部署为只读模式：可浏览页面内容，所有修改操作已被禁用。」（语义角色为状态提示）。
- **顶栏账户菜单**：匿名只读会话首项为禁用态「只读模式」（`foreground-placeholder`），分隔线后只保留「登录」（`user` 图标）；已登录账户仍是「更新密码 / 退出登录」，两个分支互斥。
- **写操作反馈**：请求被只读策略拒绝时提示「只读模式：当前部署禁止修改。」，不弹出表单校验类提示。
- 只读态**不改变**工作区版面、不隐藏列表与图表：隐藏内容会让运维误判为数据缺失。

## 11. 弹层体系（Modal / Drawer）

### 11.1 壳体规格

| 项 | Modal | Drawer |
|----|-------|--------|
| 宽度 | **480** 短表单（多数）/ **560** 多字段长表单（安装 Agent、升级 Agent、告警邮箱、新建角色） | **480**（容器、改密）/ **540** 多行 textarea（镜像仓库）/ **720** 双列（用户表单） |
| 高度 | 内容自适应 | 全高 |
| 底色 | `surface-elevated` | `surface-elevated` |
| 描边 / 圆角 | `border-subtle` 1px / `radius-md` | `border-subtle` 1px / 左缘贴屏 |
| 阴影 | `0 8px 24px shadow-strong` | `0 8px 24px shadow-strong`；改密抽屉与强制改密页用侧向投影 `-8px 0 32px shadow-medium` |
| 遮罩 | `overlay-scrim` | `overlay-scrim` |
| 头部 | 内边距 24，下边框 | 内边距 16/24，下边框 |
| 主体 | 内边距 24，间距 16 | 内边距 16（用户表单 24），间距 8 |
| 底部 | 内边距 24，右对齐，上边框 | 内边距 16/24，右对齐，上边框 |

**宽度阶梯（唯一口径）**：Modal 两档 `480 / 560`，Drawer 三档 `480 / 540 / 720`。档位由内容形态决定且只有这 5 个值——短表单用 480，多字段长表单用 560；容器与改密用 480，多行文本用 540，双列表单用 720。禁止按页面另起宽度。

**实例页遮罩裁剪约定**：弹层实例页只展示壳体与内容，不重复绘制遮罩；遮罩由基线页与 `overlay.scrim` 语义统一表达。`Confirm Delete Dialog`、`Update Password Drawer` 作为遮罩基线实例；`Change Password` 是独立整页，不绘制遮罩。其余实例页按壳体裁剪验收。

**头部**（`BeaconDialogHeader`）：28×28 `accent-primary-soft` 图标块 + 块内 15px `accent-primary` 徽标图标 + 标题（14/600）+ 右侧关闭图标（16，`foreground-muted`）。稿件徽标枚举共 12 个：`bell-ring / circle-arrow-up / delete / download / gauge / mail-check / network / package-plus / server / shield-plus / upload / user`（其余图标属其他语义位——状态徽标 `circle-check` / `circle-x`、提示 `info`、警示 `triangle-alert`、Webhook `webhook`、关闭 `x`、复制 `copy`、下拉 `chevron-down`、勾选 `check`、发送 `send`、加载 `loader-circle` 等，不进头部枚举）。三处弹层稿面不设图标块、只保留标题与关闭：`Install Agent Modal`、`Confirm Delete Dialog`、`Update Password Drawer`。图标尺寸只有四档：顶栏与工作区控件 14、导航与列表行 15、关闭与输入框内图标 16、区块标题与卡片图标块 18；行内勾选 / 下拉等内嵌小图标按所在控件取 11–13，距控件正文基线对齐。

### 11.2 按钮

| 变体 | 底 | 字 | 边框 | 几何 |
|------|----|----|------|------|
| Primary | `accent-primary` | `foreground-on-accent` 500 | — | 内边距 8/16，`radius-sm`，13px |
| Ghost | `surface-inset` | `foreground-primary` 500 | `border-primary` 1px | 同上 |

底部按钮顺序恒为「Ghost 在左、Primary 在右」。设计稿另定义了 Secondary / Danger 变体（见 `Components Showcase`），但弹层稿中只使用 Ghost 与 Primary。

**图标尺寸档（唯一口径）**：内嵌小图标与复选框 12；控件、导航、列表行、表单与表头 14；图表图标块与状态徽标 15；输入框前导图标与关闭按钮、危险提示 16；设置卡图标块 18；状态插图（空态、云上传）48；整页兜底插图（404）72。同一角色只用一档，不按页面另调；新增图标只能落到已有档位。

### 11.3 表单字段（`BeaconFormField`）

label 13px `foreground-secondary`（与输入框间距 4）→ 输入框高 36、内边距 0/12、`surface-inset` 底、`border-primary` 1px、`radius-sm`、文字 13px `foreground-primary`。多行输入以独立 textarea 呈现（稿面符号 `BeaconFormFieldTextarea`，高 80、内边距 10/12）。**弹层、抽屉与页面表单的字段一律沿用这两档几何**（只读字段同高同内边距，底色改 `surface-secondary`）；工具条内的选择器与按钮为 32 高档。

凭据类字段一律遮蔽显示（`••••`）；已保存的凭据旁标「已保存」；留空表示保留已保存值。

### 11.4 危险操作统一模式

所有删除类操作走统一的删除确认弹层（稿面 `Confirm Delete Dialog`，实现为其对应组件）：

- 文案必须包含**操作对象 + 执行通道 + 不可恢复后果**。范例：「确认删除容器? 删除操作经反向隧道下发到目标节点执行，容器内未持久化的数据将无法恢复。」
- 状态机：`等待确认 → 确认中（按钮 loading，弹窗保持打开，禁用重复提交）→ 失败反馈（保留弹窗与本地输入，并显示可定位错误）`。
- 取消不触发任何请求。

### 11.5 弹层清单与关键约束

本表覆盖 §3.1 登记的 19 个弹层页；同族弹层合并为一行并在「弹层」列写明覆盖的稿页。

| 弹层 | 关键约束 |
|------|---------|
| 安装 Collia Agent | Server 地址 / 节点标识 / 安装令牌（`••••` 遮蔽；短时令牌、兼容模式与节点绑定语义见 [release-install IR025/IR026](../../.specs/domain/release-install.md)）；命令块 mono 且**保持整条可复制**（不写 `$` 提示符、不用 `\` 手工续行，换行由容器宽度决定），块右上角提供「复制命令」入口；安装命令中的 token 必须遮蔽；界面提示需 root 或 sudo 并说明支持的架构 |
| 升级 Collia Agent | 目标节点 `beacon-server · ag_7f2a91c4`、当前版本、目标版本为「Server 镜像内置版本」；并发、排队与升级窗口见 [agent-lifecycle-update](../../.specs/domain/agent-lifecycle-update.md)；界面呈现排队 / 升级中状态，并提示升级期间该节点数据短暂中断 |
| 新建 / 编辑容器（`Add Container Drawer`、`Edit Container Drawer`） | 容器名、镜像、网络、端口、重启策略（`unless-stopped`）、环境变量、目录挂载、标签（可选）；多值字段每行一条 |
| 删除确认（`Confirm Delete Dialog`） | 所有删除类操作共用，约束见 §11.4；文案含操作对象 + 执行通道 + 不可恢复后果，失败保留弹层与本地输入 |
| 拉取镜像 | 镜像名支持 `name:tag`，省略 tag 默认 latest；界面明示操作目标为当前 Agent |
| 导入镜像 | 拖拽上传 `.tar` / `.tar.gz`，仅支持单个；提交目标为当前选中 Agent |
| 清理虚悬镜像 | 仅删除 `<none>:<none>`；被容器引用的镜像不受影响；界面必须明示清理后镜像层无法恢复 |
| 新建网络 | 名称、模式（bridge）、子网、网关、标签；界面说明新建后需在容器编辑时选择才生效 |
| 镜像仓库配置 | 每行一个 URL；保存失败保留原有配置与输入并提示原因 |
| 邮箱服务配置 | 服务器 / 端口 / 发信账号 / 密码 / 收信账号（英文逗号分隔）/ 发信测试 |
| 告警阈值（CPU / 内存 / 磁盘三个弹层） | 连续时长 + 阈值 + 当前阈值对照；阈值判定见 [monitoring-platform I013](../../.specs/domain/monitoring-platform.md) |
| 告警消息标题 | ≤128 字符、不支持换行；校验文案必须可见 |
| 创建 / 编辑用户（`Add User Drawer`、`Edit User Drawer`） | 用户名唯一、角色、备注、状态（禁用即不可登录）；角色决定可见菜单与接口权限 |
| 创建角色（`Create Role Modal`） | 角色名与备注、按接口分组勾选可授权接口（带「已选 N / M」「全选」「清空」）、状态默认启用；权限编排约束见 [monitoring-platform I009](../../.specs/domain/monitoring-platform.md) |
| 修改密码 | 强制版为独立居中整页、无关闭/取消入口；非强制版为 480 宽可取消抽屉；改密后需重新登录 |

## 12. 组件基线与状态模型

### 12.1 设计局部符号

稿内以 symbol 形式复用组件（`beacon.ax` 11 个）：

| 符号 | props | 实例数 |
|------|-------|--------|
| `BeaconNavItem` / `BeaconNavItemActive` | `label`, `icon`(activity/package/settings) | 26 / 13 |
| `BeaconStatusItem` | `label`, `value` | 117（13 页 × 9 项） |
| `BeaconStatusTagSuccess` / `Danger` / `Neutral` | `label` | 16 / 3 / 3 |
| `BeaconDialogHeader` | `title`, `badge`（图标枚举见 §11.1） | 0（稿面未实例化，几何口径见 §11.1） |
| `BeaconDialogButtonPrimary` / `Ghost` | `label` | 16 / 18 |
| `BeaconFormField` | `label`, `value` | 13 |
| `BeaconFormFieldTextarea` | `label`, `value` | 7 |

> 这些是**设计稿内部的可复用构件**，不是前端组件名；实现侧不要求同名文件，但几何与语义必须等价。设计符号到源码的索引见 [模块实现文档](../../.docs/modules/beacon-web.md)。

### 12.2 组件基线清单（`Components Showcase`）

基线页按分区组织，顺序固定：Button（Primary / Secondary / Danger / Ghost，MD / SM）→ FormField（标签 / 输入 / 选项 / 备注）→ SettingsCard → ChartCard → ModalShell & DrawerShell → States（状态标签、加载态、空态、带最后采样时间的过期提示）→ LineCharts（曲线图）→ Navigation（导航菜单）→ Feedback（反馈提示）。分区小标题统一为 `<英文名> · <中文名>`（如 `States · 状态与反馈`、`LineCharts · 曲线图`、`Navigation · 导航菜单`、`Feedback · 反馈提示`）。

基线页同时声明：**加载态保留布局尺寸（骨架或轻量 loading 覆盖），错误态给出可定位反馈，空态给出引导与刷新入口。**

分组标题下的小节条（3×14、`radius-xs`、`accent-primary`）是 `SettingsCard` 内的组件级几何量，不升级为全局圆角或间距档。

**基线页的基准范围**：`Components Showcase` 中的 ModalShell / DrawerShell 只提供**最小档 480 的几何与壳体规格**（头部、主体、底部内边距与描边）作为基准；宽度不是基准项，完整宽度阶梯见 §11.1。页面实例使用 540 / 560 / 720 不构成对基线页的偏离。基线页自身画布为 1440 宽，与其余页面同一基准，不单独设 1280 画布。

**规范页归属**：分组索引中不单设「Design Tokens」与「States」两页——色板与 token 表的规范来源是 §5.1，状态模型的表达是 §12.3。`Components Showcase` 内部可以有标注为「States · 状态与反馈」的**分组区块**（该页自己的分区标题，不是独立页、也不进分组索引）；分组索引里不得再引用这两个页名。若未来需要可视化色板，按「新增页面的最低要求」（根规范 §16）正式建页并在此登记。

### 12.3 控制台状态模型

九种状态的共同语义见根规范 §4.1；本表只登记控制台的 token、几何与适用元素，未列出的语义沿用根规范。

| 状态 | 控制台表达 | 适用 |
|------|-----------|------|
| 默认 | 内容直接呈现 | 全局 |
| Hover | `accent-primary-hover`（按钮 / 导航项 / 链接与分页、下拉项）；表格行悬停用 `accent-primary-soft` 浅底 | 按钮、导航项、表格行、链接 |
| Focus | `outline: 2px solid accent-primary` + `offset 2px`，跟随元素圆角 | 按钮、导航项、输入框、表格行、链接、弹层内控件 |
| Disabled | `foreground-placeholder` 文字 / 禁用描边 | 镜像使用中不可删除、批量操作未选时 |
| Loading | 骨架或轻量 loading 覆盖，保留布局尺寸 | 列表、图表卡、工作区首次挂载 |
| Empty | 标题 + 一句因果说明 + 可执行入口（§7.4、§8.5） | 无 Agent、无搜索结果 |
| Stale / 过期 | `accent-warning` 标注 + 「最后采样」时间 + 明示不判断阈值（§7.5） | 监控采样中断 |
| Error | 可定位错误 + 保留当前页面与本地输入（§11.4） | 请求失败 |
| Success | 与失败反馈分开的完成提示 | 请求成功 |

## 14. 文案与语气

### 14.1 控制台

通用禁令、通用写法与公开标识白名单见根规范 §14；本节只写控制台语气。

中文为主，技术名词保留英文（Agent、Docker、CPU、Webhook、token、daemon.json）。状态提示用短句：「运行中」「已停止」「实时」「数据过期」「等待 Agent 续传」。空态与危险操作按根规范 §14 的通用写法成文，空态示例：「在目标主机执行安装命令接入 collia Agent，连接成功后会自动展示当前节点的监控数据。」

界面提供中文与英文两套文案，首次打开按浏览器语言初始化，用户选择持久化优先；英文模式下所有可见界面文案（含监控图表、过期态、表格与表单校验）以及后端返回的资源名、内置角色名、默认告警标题、审计操作与错误提示均在展示层输出英文，不改变后端存储值。

## 15. 无障碍与响应式

### 15.1 控制台

共同底线（字号下限、焦点可见性、键盘可达、溢出边界）见根规范 §15；本节只声明控制台的产品面差异。

| 项 | 要求 |
|----|------|
| 设计视口 | 只设计 1440px 一档版面；控制台不提供平板 / 移动重排稿 |
| 最小支持宽度 | **1280px**；1280–1439 保持同一版面结构，由栅格与表格列按比例收缩，不重排、不隐藏列，顶栏与底部状态栏固定高度不压缩 |
| 低于最小支持宽度 | 由页面横向滚动承载；禁止折叠导航、隐藏品牌字标或改为移动布局 |
| 断点集合 | 无重排断点：1280–1440 连续收缩，不引入中间断点 |
| 最小可点区域 | 顶栏图标 32px、工具条控件 32px、表单控件 36px |
| 键盘焦点环 | 2px `accent-primary` + 2px offset，跟随元素圆角，只在 `:focus-visible` 下呈现；全站链接不得被 `outline: none` 覆盖 |
| 溢出策略 | 最小支持宽度内无页面级横向溢出；表格、图区等组件内部滚动区域需有明确边界与焦点可达性 |
| 移动端规则 | 不适用（控制台不提供移动布局） |

## 16. 变更治理与视觉验收

### 16.1 控制台验收

验收口径（对照对象、无浏览器时的阻塞标记、行为测试边界）见根规范 §16；本节只列视口与页面清单。

- **1440px**：监控 / 容器 / 设置三工作区，以及登录、强制改密、404、只读部署与 §3.1 登记的 19 个弹层页。
- **1280px**：确认不重排、不隐藏列，顶栏与底部状态栏高度不压缩。
- **1100px**（低于最小支持宽度）：确认出现页面横向滚动而非移动布局。
