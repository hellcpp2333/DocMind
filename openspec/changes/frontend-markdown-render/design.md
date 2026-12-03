# Design

## 渲染管线

```
m.content（模型原始 Markdown）
  → marked.parse({ gfm: true, breaks: true, async: false })
  → DOMPurify.sanitize（默认配置，移除 script/事件属性）
  → v-html 注入 .md-body
```

- `async: false` 强制 `marked.parse` 返回 `string`（v9+ 类型为 `string | Promise<string>`，此处以注释说明类型断言原因）。
- `DOMPurify.sanitize` 使用默认白名单，禁止 `<script>`、内联事件；链接保留但添加 `target="_blank" rel="noopener"` 钩子（`ADD_ATTR: ['target']` + afterSanitize 钩子或直接允许 rel）。实现取最简：`ADD_ATTR: ['target']` 并在 sanitize 前给所有 `<a>` 补 `target="_blank"`，由 DOMPurify 默认策略兜底。
- 流式期间对部分内容逐帧渲染；`marked` 对未闭合语法容错输出，光标 `▍` 放在 `md-body` 同级 `<span>`，不进入 HTML。

## 样式作用域

`v-html` 注入的节点不带 scoped attribute，必须使用 `:deep()`：

```vue
<style scoped>
.md-body :deep(h1) { … }
.md-body :deep(pre) { … }
</style>
```

## 测试

- 离线：SFC 编译 + TS 解析 + StyleKit lint（类名不变，md-body 为新增普通类）。
- `markdown.ts` 纯函数依赖 DOM（DOMPurify），沙箱无 vitest/jsdom，单元测试在开发机补充；本提案先交付实现。
