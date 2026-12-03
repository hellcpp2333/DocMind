# Tasks

- [x] 1.1 `service/session`：cb 内容换行转义为多行 `data:` 行。
- [x] 1.2 `controller/session`：两处 `SSEvent("error")` 改为统一 data 错误帧。
- [x] 1.3 `api/chat.ts`：多行 data 拼接、`expectsSessionId`、`onError`。
- [x] 1.4 `AIChatView`：接入 `expectsSessionId` 与 `onError`（toast + 结束光标）。
- [x] 2.1 SFC 编译、TS 解析、StyleKit lint、BOM 检查；`go build`、`go vet`、`go test ./...`。
- [x] 2.2 `openspec validate fix-chat-stream-protocol --strict --no-interactive`。
- [ ] 3.1 手工验证：新会话流式/同步发送均出现 AI 回复；含空行的长回复完整渲染；后端失败时出现错误提示（需浏览器）。
