# Tasks

- [x] 1.1 `package.json` 增加 `marked ^12`、`dompurify ^3.1`。
- [x] 1.2 新增 `src/utils/markdown.ts`：parse + sanitize + 链接安全属性。
- [x] 1.3 `AIChatView.vue`：助手消息 `v-html` 渲染、用户消息保持纯文本、光标外置。
- [x] 1.4 增加 `:deep(.md-body …)` Markdown 元素样式。
- [x] 2.1 SFC 编译、TS 解析、StyleKit lint、BOM 检查。（marked/dompurify 未安装，node 运行时测试需开发机）
- [x] 2.2 `openspec validate frontend-markdown-render --strict --no-interactive`。
- [ ] 3.1 手工验证：带标题/列表/代码块/表格的回答正确渲染；`<script>` 注入被消毒；流式中途渲染正常（需浏览器 + 开发机 npm install）。
