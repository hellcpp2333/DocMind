# Tasks

## 1. 工程骨架

- [x] 1.1 创建 `vue-frontend/`：`package.json`（vue 3.4、vue-router 4、pinia、axios、tailwindcss、vite、vue-tsc、typescript）、`index.html`、`tsconfig*.json`。
- [x] 1.2 `vite.config.ts`：端口 8080，`/api` 代理到 `http://localhost:9090/api/v1`。
- [x] 1.3 `tailwind.config.ts`：`darkMode: 'class'`，`fontFamily` 映射 serif/sans/mono；`postcss.config.js`。
- [x] 1.4 `src/styles/theme.css`：`:root`/`.dark` 的 `--mv-*` 变量、`.mv-sidebar`、`.mv-panel`。
- [ ] 1.5 `npm install` 并确认 `vue-tsc --noEmit`、`vite build` 可运行。（沙箱无外网，需在开发机执行）

## 2. 主题与基础组件

- [x] 2.1 `stores/theme.ts` + `composables/useTheme.ts`：系统偏好初始化、手动切换、localStorage 持久化。
- [x] 2.2 `components/ui/`：AppButton、AppCard、AppInput、AppDialog、AppToast、AppSidebar，类名满足 StyleKit required。
- [x] 2.3 `App.vue`：`<RouterView>`、全局 Toast、主题切换按钮。

## 3. 路由与 API 层

- [x] 3.1 `router/index.ts`：六条路由 + `requiresAuth` 守卫 + `/` 重定向。
- [x] 3.2 `stores/auth.ts`：token 读写、logout（清 token → `/login`）。
- [x] 3.3 `types/api.ts`：`ApiResponse<T>`、Login/Register/Session/History/Document/TTS/Image DTO。
- [x] 3.4 `api/http.ts`：axios 实例、Bearer 注入、401 处理、`status_code !== 1000` 统一 reject。
- [x] 3.5 `api/{auth,chat,document,tts,image}.ts`：按设计表的接口函数。

## 4. 页面

- [x] 4.1 LoginView / RegisterView：表单校验、验证码按钮 60s 倒计时、错误 toast。
- [x] 4.2 MenuView：三张入口卡片（聊天 / 文档库 / 图像识别）+ 退出登录确认。
- [x] 4.3 AIChatView：会话侧栏、新聊天、历史同步、modelType 下拉、流式开关、文档范围多选、发送/中止、TTS 播放。
- [x] 4.4 DocumentsView：多文件选择与上传（限制 .txt/.md/.csv/.html/.pdf/.docx/.pptx/.xlsx，单文件 ≤10MB）、逐文件结果、processing 轮询、indexed/failed 状态标识。
- [x] 4.5 ImageRecognitionView：`image` 字段上传、结果展示。

## 5. 验收

- [x] 5.1 `stylekit_lint_code(slug=macos-vibrancy)` 对所有 `.vue` 模板类名通过，`checkRequired` 覆盖 button/card/input。
- [ ] 5.2 `vue-tsc --noEmit` 无错误；`npm run build` 成功。（沙箱以 compiler-sfc 编译 13 个 SFC + babel 解析 16 个 TS 文件均通过；完整类型检查需开发机执行）
- [ ] 5.3 手工走通（需后端 + 浏览器）：登录 → 菜单 → 上传文档 → 轮询到 indexed → RAG 聊天选中文档 → 回答引用文档内容。
- [ ] 5.4 明暗主题切换（需浏览器）后无残留渐变/发光；对比度抽查登录页与聊天页。
- [x] 5.5 `openspec validate vue3-frontend-macos-vibrancy --strict --no-interactive`。
