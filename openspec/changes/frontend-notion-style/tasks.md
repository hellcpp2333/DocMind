# Tasks

- [x] 1.1 `tailwind.config.ts`：移除 `light` 变体与衬线字体映射，恢复标准 `darkMode: 'class'`。
- [x] 1.2 `theme.css`：`:root` 改 Notion 亮色令牌，`.dark` 改 Notion 暗色；删除 `mv-sidebar` 毛玻璃，新增 `.nv-sidebar`/`.nv-panel`。
- [x] 1.3 `index.html` + `stores/theme.ts`：切换目标改回 `.dark`。
- [x] 2.1 重绘 `components/ui` 六个组件为 Notion required 基类 + `dark:` 变体。
- [x] 2.2 重绘 `App.vue` 与六个 views；聊天区按「纸面 + 浅蓝用户气泡」布局；会话列表加 Drag Handle Illusion。
- [x] 3.1 StyleKit lint：`slug=notion-style`，`checkRequired=[button,card,input]`，全部模板通过且无禁止类。
- [x] 3.2 `vue-tsc --noEmit`、SFC 编译、TS 解析离线检查通过。
- [x] 3.3 `openspec validate frontend-notion-style --strict --no-interactive`。
- [ ] 3.4 手工验证明暗两套主题与聊天/文档/登录全流程（需浏览器）。
