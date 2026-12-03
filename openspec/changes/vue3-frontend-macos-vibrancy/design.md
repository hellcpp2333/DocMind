# Design

## 技术选型

| 关注点 | 选择 | 理由 |
|--------|------|------|
| 构建 | Vite 5 | 参考 Vue CLI 已停止演进；vue-best-practices 推荐 Vite |
| 语言 | TypeScript + `<script setup>` | 规范要求；禁用 `any` / `@ts-ignore` |
| 路由 | Vue Router 4（`createWebHistory`） | 与参考一致，`meta.requiresAuth` 守卫不变 |
| 状态 | Pinia（`auth`、`theme` 两个 store） | 跨组件共享 token 与主题；组件内状态一律 `ref` |
| 样式 | Tailwind CSS 3 + CSS 变量 | StyleKit tokens 与 lint 规则以 Tailwind 类为载体 |
| HTTP | axios | 与参考一致，保留拦截器语义 |
| UI 组件 | 自绘（Button/Card/Input/Dialog/Toast） | Element Plus 默认主题违反 lint（渐变、`rounded-full`、装饰动画） |

## 目录结构

```
vue-frontend/
├── index.html
├── package.json
├── vite.config.ts              # 端口 8080，/api → localhost:9090/api/v1
├── tailwind.config.ts          # darkMode: 'class'，fontFamily 映射 serif/sans/mono
├── tsconfig.json / tsconfig.node.json
└── src/
    ├── main.ts
    ├── App.vue                 # <RouterView> + 全局 Toast 出口
    ├── styles/theme.css        # :root / .dark 的 --mv-* 变量 + 毛玻璃工具类
    ├── config/app.json         # baseUrl
    ├── router/index.ts         # 路由表 + beforeEach 守卫
    ├── stores/auth.ts          # token 读写、logout
    ├── stores/theme.ts         # 'light' | 'dark'，localStorage 持久化
    ├── api/http.ts             # axios 实例 + 拦截器
    ├── api/{auth,chat,document,tts,image}.ts
    ├── types/api.ts            # ApiResponse<T>、各 DTO
    ├── composables/useTheme.ts # 初始化系统偏好 + 切换
    ├── components/ui/          # AppButton, AppCard, AppInput, AppDialog, AppToast, AppSidebar
    └── views/
        ├── LoginView.vue
        ├── RegisterView.vue
        ├── MenuView.vue
        ├── AIChatView.vue
        ├── DocumentsView.vue
        └── ImageRecognitionView.vue
```

## 路由表（对齐参考）

| 路径 | 组件 | 守卫 | 说明 |
|------|------|------|------|
| `/` | redirect `/login` | — | |
| `/login` | LoginView | — | |
| `/register` | RegisterView | — | 邮箱 + 验证码 + 密码 |
| `/menu` | MenuView | requiresAuth | 功能入口卡片 |
| `/ai-chat` | AIChatView | requiresAuth | 会话侧栏 + 聊天区 |
| `/documents` | DocumentsView | requiresAuth | **新增**：多文件上传、状态轮询 |
| `/image-recognition` | ImageRecognitionView | requiresAuth | |

守卫：`to.matched.some(r => r.meta.requiresAuth) && !token → /login`。

## 接口映射（`src/api/*`）

axios `baseURL = '/api'`，请求拦截注入 `Authorization: Bearer`，响应拦截：HTTP 401 → 清 token → `/login`。业务层统一处理 `{ status_code, status_msg }`，`status_code !== 1000` 时 toast `status_msg` 并 reject。

| 模块 | 方法 | 路径 | 请求 | 响应字段 |
|------|------|------|------|---------|
| auth | POST | `/user/login` | `{username,password}` | `token` |
| auth | POST | `/user/captcha` | `{email}` | — |
| auth | POST | `/user/register` | `{email,captcha,password}` | `token?` |
| chat | GET | `/AI/chat/sessions` | — | `sessions[]` |
| chat | GET | `/AI/chat/history` | `?sessionId=` | `history[]` |
| chat | POST | `/AI/chat/send-new-session` | `{question,modelType,document_ids?}` | `Information,sessionId` |
| chat | POST | `/AI/chat/send` | `{question,modelType,sessionId,document_ids?}` | `Information` |
| chat | POST | `/AI/chat/send-stream-new-session` | 同上 | SSE：首行 `{sessionId}`，末行 `[DONE]` |
| chat | POST | `/AI/chat/send-stream` | 同上 | SSE |
| document | POST | `/file/upload` | multipart `file`(可重复) | `documents[]` |
| document | GET | `/file/query` | `?document_id=` | `document` |
| tts | POST | `/AI/chat/tts` | `{text}` | `task_id` |
| tts | GET | `/AI/chat/tts/query` | `?task_id=` | `task_status,task_result` |
| image | POST | `/image/recognize` | multipart `image` | `class_name` |

## 关键交互

- **modelType**：下拉固定 `1 阿里百炼 / 2 RAG / 3 MCP`，默认 `2`（RAG 是本项目核心能力）。会话缓存绑定首次 modelType，前端在切换 modelType 时自动新建会话。
- **document_ids**：聊天区提供「文档范围」选择器，默认空（全部文档），可多选；传给后端的 ID 来自 `/file/query` 可见的 `indexed` 文档。
- **流式**：`fetch` + `ReadableStream` 读取 SSE，按 `\n\n` 分帧解析 `data:` 行；`[DONE]` 结束。流式期间按钮 disabled。
- **文档状态**：上传后对 `processing` 文档每 3s 轮询 `/file/query`，直至 `indexed`/`failed` 或 60 次超时。
- **TTS**：沿用参考的创建 → 等 5s → 每 2s 轮询，最多 30 次；成功后 `new Audio(url).play()`。
- **Markdown 渲染**：不使用 `v-html` 拼接（XSS），改用 `marked` + `DOMPurify` 或纯文本 + 轻量 `computed` 渲染；本提案选纯文本 + `<pre-wrap>`，避免新增依赖。

## 明暗主题

| 令牌 | 暗色（规范原版） | 亮色（同构变体） |
|------|-----------------|-----------------|
| bg-deep | `#1c1c1e` | `#f5f5f7` |
| bg-mid | `#2c2c2e` | `#e8e8ed` |
| bg-surface | `#3a3a3c` | `#d1d1d6` |
| border | `white/8–white/12` | `black/8–black/12` |
| text | `white/95`, `white/70`, `white/40` | `black/85`, `black/60`, `black/40` |
| sidebar | `rgba(28,28,30,.8)` + `backdrop-blur-xl` | `rgba(245,245,247,.8)` + `backdrop-blur-xl` |
| accent | `#0a84ff` | `#0a84ff` |

实现：**基类即暗色规范值**（满足 StyleKit required 类的逐字匹配），亮色通过 `<html class="light">` 启用自定义 `light:` 变体覆盖，类名写成 `bg-[#2c2c2e] light:bg-[#e8e8ed]`。实测 lint 对 required 类**不剥离** `dark:` 前缀，故不能采用"亮色基类 + dark: 变体"的写法。`light` 变体由 `tailwind.config.ts` 的 `addVariant('light', '.light &')` 注册。默认值取 `matchMedia('(prefers-color-scheme: dark)')`，用户手动切换后写 `localStorage.theme`。

## StyleKit 实现契约

| 组件 | 必需类（不可省略） |
|------|-------------------|
| Button | `rounded-lg transition-colors duration-200` |
| Card | `bg-[#2c2c2e] border border-white/8 rounded-xl`（亮色用 `dark:` 变体满足） |
| Input | `bg-[#1c1c1e] border border-white/10 rounded-lg text-white/90 placeholder-white/30 focus:outline-none focus:border-white/25 transition-colors duration-200` |

禁止：`bg-gradient-*`、`shadow-lg/xl/2xl`、`rounded-3xl/full`、`animate-*`、`border-2+`、`text-yellow-400/pink-500/green-400`。

过渡仅 `transition-colors duration-200 ease-out`；`prefers-reduced-motion` 下关闭位移。

## 风险

- StyleKit 资产中的 `code` 片段（渐变、pulse 动画）与其 tokens/lint 自相矛盾；本提案以 tokens 与 lint 规则为唯一契约，不采用该片段。
- 亮色主题是规范之外的扩展，需人工核对对比度 ≥ WCAG AA。
- 参考前端的 `timeout: 0` 保留，但流式与上传需各自的超时/中止控制（`AbortController`）。
