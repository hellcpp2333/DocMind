# Why

前端当前按 StyleKit「macOS 毛玻璃」（macos-vibrancy）实现：深灰三层底、衬线标题、侧栏 backdrop-blur。项目定位是文档知识库工具，Notion 风格（米色纸面、低信噪比反馈、无浮起无缩放）更贴合阅读与写作场景。用户要求整体切换到同一 StyleKit 规范下的「Notion 风格」（notion-style）。

# What Changes

- 全站视觉令牌从 macOS Vibrancy 迁移到 Notion Style：页面底色 `#f7f6f3`、面板白色、正文 `#37352f`、边框 `border-gray-200`、hover 仅 `#f7f6f3 → #efedea`、active `#e3e1db`，统一 `transition-colors duration-150`。
- 组件基类改为 Notion required 类：Button `rounded-md text-sm font-medium hover:bg-gray-100 transition-colors duration-150`；Card `bg-white rounded-lg`；Input `bg-transparent border-0 border-transparent rounded-none text-gray-900 focus:outline-none transition-all focus:border-b-2 focus:border-b-[#2383e2]`。
- 字体回归系统栈（Notion 为无衬线文档风格，撤掉衬线标题）；删除侧栏 backdrop-blur 与 `mv-sidebar` 毛玻璃语义，改为 `bg-[#f7f6f3]` + 右侧 1px `border-gray-200`。
- 遵守 dontList：无 translate/scale 动画（brief 中 `active:scale-95` 与 dontList 冲突，以 dontList 为准）、无渐变、无 `rounded-2xl/3xl/full`、无 `shadow-2xl/inner`；会话列表采用 Drag Handle Illusion（`group-hover` 时 `⋮⋮` 从 opacity-0 到 opacity-100）。
- 主题机制反转：规范为亮色单主题，**基类即亮色规范值**，暗色通过既有 `dark:` 变体提供 Notion 官方暗色配色（`#191919` 底、`#202020` 面板、`#e9e9e7` 正文、`white/10` 边框），属项目适配并在 design.md 记录；明暗切换行为不变。
- 同批后端修复（`fix-session-history-persistence`）不影响本次样式改动；历史接口字段无变化，前端无需配合修改。

## Capabilities

### New Capabilities

- `notion-style-adoption`: Notion 风格令牌落地、明暗主题适配与 lint 验收。

### Modified Capabilities

- `vue-frontend-shell`：布局与主题切换的视觉载体更换。
- `vue-frontend-pages`：六个页面按 Notion 风格重绘类名，交互逻辑不变。

# Impact

- 修改文件：`src/styles/theme.css`、`tailwind.config.ts`、`index.html`、`src/stores/theme.ts`、`src/components/ui/*.vue`（6 个）、`src/views/*.vue`（6 个）、`src/App.vue`。
- 不改 `api/`、`router/`、`types/` 与任何交互逻辑；不改后端。
- `light:` 自定义变体移除，恢复 Tailwind 标准 `darkMode: 'class'` + `dark:` 变体。
