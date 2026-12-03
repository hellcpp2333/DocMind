# Why

AI 回复内容是 Markdown 格式（模型输出标题、加粗、列表、代码块），但聊天页用 `{{ m.content }}` 纯文本插值渲染，用户看到的是 `**加粗**`、`### 标题` 等原始符号。参考前端的正则替换 + `v-html` 方案仅覆盖少量语法且存在 XSS 风险（未消毒直接注入），不迁移。

# What Changes

- 新增 `src/utils/markdown.ts`：`marked` 解析（GFM + breaks）→ `DOMPurify.sanitize` 消毒 → 返回 HTML 字符串；导出 `renderMarkdown`，不导出中间状态。
- `AIChatView.vue`：助手消息改用 `<div class="md-body" v-html="renderMarkdown(m.content)">`；用户消息保持纯文本插值（不渲染用户输入的 Markdown，避免误渲染）；流式光标 `▍` 移到 `md-body` 之外，避免混入 HTML。
- `AppDialog` 不受影响；仅聊天页改动。
- 样式：`AIChatView.vue` 增加 scoped `:deep(.md-body …)` 规则，覆盖标题、段落、列表、代码块、行内代码、引用、表格、链接、分割线；代码块等宽字体 + 浅灰底；链接用 `#2eaadc` 并保持 hover 下划线，符合 Notion 风格。
- 依赖：新增 `marked ^12` 与 `dompurify ^3.1`（均为 Markdown 渲染的最小必需依赖；沿用用户在开发机 `npm install`）。

## Capabilities

### Modified Capabilities

- `vue-frontend-pages`: 助手消息按 Markdown 渲染，用户消息保持纯文本，所有注入 HTML 必须经 DOMPurify 消毒。

# Impact

- 修改文件：`vue-frontend/src/utils/markdown.ts`（新增）、`vue-frontend/src/views/AIChatView.vue`、`vue-frontend/package.json`。
- 不改后端；TTS 朗读继续使用原始 `m.content`（本提案不处理 Markdown 转纯文本朗读）。
