# Tasks

- [x] 1.1 修改 `vue-frontend/src/types/api.ts`：`HistoryItem` → `is_user`/`content`，`SessionItem` → `sessionId`/`name`。
- [x] 1.2 修改 `vue-frontend/src/views/AIChatView.vue`：`loadSessions` 读 `s.name` 并稳定排序；`syncHistory` 读 `h.is_user`/`h.content`；4001 给明确提示。
- [x] 2.1 运行 `vue-tsc --noEmit` 与 StyleKit lint。
- [x] 2.2 运行 `openspec validate fix-chat-history-loading --strict --no-interactive`。
- [ ] 3.1 手工验证（需浏览器）：点击历史会话能看到完整消息。
