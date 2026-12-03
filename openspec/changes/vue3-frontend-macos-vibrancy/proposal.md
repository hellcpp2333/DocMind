# Why

DocMind 后端（登录、RAG 聊天、文档上传/状态、TTS、图像识别）已可用，但没有配套前端，所有能力只能靠 APIPost 手工验证。现有参考前端 `GopherAI-v2/vue-frontend` 基于 Vue CLI + Options API + Element Plus，存在三个问题：Options API 与 `<script setup>` 规范相悖；Element Plus 默认主题（渐变、圆角胶囊、装饰动画）与「macOS 毛玻璃」风格规范的 lint 规则直接冲突；参考实现没有文档库与处理状态页面，无法覆盖本项目新增的异步文档摄取链路。

# What Changes

- 在项目根目录新建独立前端工作目录 `vue-frontend/`，技术栈为 Vite + Vue 3 + TypeScript + `<script setup>` + Vue Router 4 + Pinia + Tailwind CSS，不引入 Element Plus。
- 接口逻辑与路由布局沿用参考前端：`/login`、`/register`、`/menu`、`/ai-chat`、`/image-recognition`，新增 `/documents` 文档库页面；`requiresAuth` 路由守卫、`localStorage` token、401 跳转、开发代理 `/api → http://localhost:9090/api/v1` 与参考一致。
- 全站按 StyleKit「macOS 毛玻璃」（`macos-vibrancy`）实现：三层灰阶、侧边栏 backdrop-blur、1px 半透明边框、衬线标题/无衬线正文/等宽代码、无渐变无发光无装饰动画。
- 在规范基础上补充明暗双主题：暗色为规范原版，亮色为同构的 macOS 浅色变体（`#f5f5f7 → #e8e8ed → #d1d1d6`，`black/8–black/12` 边框），通过 Tailwind `dark:` 变体与 CSS 变量实现，默认跟随系统，可手动切换并持久化。
- 所有组件类名通过 `stylekit_lint_code(slug=macos-vibrancy)` 校验，禁止清单中的类一律不出现。

## Capabilities

### New Capabilities

- `vue-frontend-shell`: 应用骨架、路由与守卫、主题切换、布局。
- `vue-frontend-api`: axios 实例、拦截器、按后端模块拆分的类型化接口函数。
- `vue-frontend-pages`: 登录/注册/菜单/聊天/文档库/图像识别六个页面。
- `macos-vibrancy-adoption`: 设计令牌落地、明暗主题、StyleKit lint 验收。

# Impact

- 新增目录：`vue-frontend/`（含 `package.json`、`vite.config.ts`、`tailwind.config.*`、`tsconfig*.json`、`index.html`、`src/`）。
- 不修改任何 Go 代码；后端端口 9090 通过开发代理对接，无需 CORS。
- 参考前端的 Element Plus 依赖不迁移，自绘 Button/Card/Input/Dialog/Toast 基础组件。
- StyleKit 中文 design.md 因沙箱网络受限未能拉取，本提案以 MCP brief（英文）、tokens、lint 规则与组件配方为契约来源。
