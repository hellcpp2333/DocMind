# DocMind 前端

Vite + Vue 3 + TypeScript + `<script setup>` + Tailwind CSS，视觉遵循 StyleKit「Notion 风格」（notion-style）规范：米色纸面 #f7f6f3、低信噪比反馈、无浮起无缩放；暗色为项目适配的 Notion 暗色配色。

## 启动

```bash
npm install
npm run dev      # http://localhost:8080，/api 代理到 localhost:9090/api/v1
npm run build    # vue-tsc --noEmit && vite build
```

## 目录

```
src/
├── api/          axios 实例 + 按后端模块拆分的接口函数
├── components/ui AppButton / AppCard / AppInput / AppDialog / ToastHost / AppSidebar
├── composables/  useToast
├── router/       六条路由 + requiresAuth 守卫
├── stores/       auth（token）/ theme（明暗）/ documents（已索引文档缓存）
├── styles/       theme.css：:root 亮色规范值，.dark 暗色适配
└── views/        Login / Register / Menu / AIChat / Documents / ImageRecognition
```

## 主题约定

基类即暗色规范值（StyleKit required 类），亮色通过 `<html class="light">` 启用 `light:` 变体覆盖。新增元素必须同时写基类和 `light:` 变体。

## 校验

- `npm run typecheck`
- `npx stylekit lint`（或 MCP `stylekit_lint_code`，slug=macos-vibrancy）
