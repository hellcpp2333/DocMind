# Design

## 令牌映射

| 令牌 | macOS Vibrancy（旧） | Notion 亮色（规范） | Notion 暗色（项目适配） |
|------|---------------------|--------------------|----------------------|
| 页面底色 | `#1c1c1e` | `#f7f6f3` | `#191919` |
| 面板 | `#2c2c2e` | `#ffffff` | `#202020` |
| 交互面 | `#3a3a3c` | `#efedea`（hover）/`#e3e1db`（active） | `#2f2f2f` |
| 正文 | `white/95` | `#37352f` | `#e9e9e7` |
| 次级 | `white/70` | `gray-600` | `#9b9a97` |
| 弱化 | `white/40` | `gray-400` | `#6f6e69` |
| 边框 | `white/8–12` | `gray-200` | `white/10` |
| 强调 | `#0a84ff` | `#2eaadc`（链接/聚焦下划线 `#2383e2`） | `#2eaadc` |
| 过渡 | `duration-200` | `duration-150` | 同左 |

## 组件基类（required，逐字）

```html
<!-- Button -->
rounded-md text-sm font-medium hover:bg-gray-100 transition-colors duration-150
<!-- Card -->
bg-white rounded-lg
<!-- Input -->
bg-transparent border-0 border-transparent rounded-none text-gray-900 focus:outline-none transition-all focus:border-b-2 focus:border-b-[#2383e2]
```

主按钮：`bg-[#2eaadc] text-white hover:bg-[#2383e2]`；次按钮：`bg-gray-100 text-gray-700 hover:bg-[#efedea]`；幽灵按钮：`bg-transparent hover:bg-gray-100`。全部无浮起、无缩放。

## 主题机制

规范仅定义亮色；基类即规范亮色值（满足 lint required 逐字匹配，沿用 macos-vibrancy 实测结论），暗色经标准 `dark:` 变体覆盖。`tailwind.config.ts` 移除自定义 `light` 变体，`darkMode: 'class'`；`theme store` 切换 `<html class="dark">`；`index.html` 首帧脚本按偏好加 `dark`。

## 标志性交互

- 会话列表项：`group` + `⋮⋮` 拖拽把手 `opacity-0 group-hover:opacity-100`（Drag Handle Illusion）。
- 列表/菜单项 hover：`bg-[#f7f6f3] → bg-[#efedea]`，active `bg-[#e3e1db]`，无位移。
- 聊天气泡去重强调：助手消息直接排在纸面上（无卡片底），用户消息浅蓝底 `bg-blue-50`，贴近 Notion 阅读体验。

## 风险

- 暗色为规范外适配，对比度需人工抽查（`#e9e9e7` on `#191919` ≈ 12.6:1，达标）。
- `active:scale-95`（tokens）与 dontList 冲突，已按 dontList 禁用缩放；lint 禁止清单不含 scale，需在 code review 层面把关。
