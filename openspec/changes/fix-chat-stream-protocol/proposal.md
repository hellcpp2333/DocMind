# Why

流式聊天存在三个可从代码直接证实的缺陷，共同表现为"发送新消息后 AI 回复不出现"：

1. **SSE 帧边界被内容破坏**：`StreamMessageToExistingSession` 的回调直接写 `data: <msg>\n\n`。模型回复是 Markdown，段落间必有 `\n\n`；内容中的空行会把一个事件拆成两帧，后半段变成无 `data:` 前缀的裸行，前端解析器将其整段丢弃。回复越长、段落越多，丢失越严重。
2. **错误事件对前端不可见**：控制器用 `c.SSEvent("error", gin.H{...})` 上报失败。前端解析器只处理 `data:` 行，没有错误分支——流式失败时气泡空白、光标卡住、无任何提示；`event: error` 帧携带的 `data` 还会被当成正文 JSON 注入气泡。
3. **sessionId 帧误判**：`tryParseSessionFrame` 对所有以 `{` 开头的 payload 尝试解析；模型输出 JSON 且含 `sessionId` 字段时该内容块被吞。

# What Changes

- `service/session.StreamMessageToExistingSession`：回调按 SSE 标准把内容中的换行转义为多行 `data:` 行（`strings.ReplaceAll(msg, "\n", "\ndata: ")`），帧边界不再被内容破坏。
- `controller/session`：两处 `c.SSEvent("error", …)` 改为直接写 `data: {"error": "…"}\n\n` + Flush，错误统一走 data 通道。
- `api/chat.ts streamChat`：帧内多行 `data:` 按 `\n` 拼接；新增 `expectsSessionId` 选项（仅新会话路径为 true，且只对首个数据帧尝试解析 sessionId）；新增 `onError` 回调处理 `{"error": …}` 帧。
- `AIChatView.send`：流式调用传入 `expectsSessionId` 与 `onError`；错误时 toast 并结束光标。

## Capabilities

### Modified Capabilities

- `vue-frontend-api`: SSE 解析支持多行 data、显式错误帧与受限的 sessionId 帧识别。
- `session-history`: 流式聊天错误通过统一 data 帧上报。

# Impact

- 修改文件：`controller/session/session.go`、`service/session/session.go`、`vue-frontend/src/api/chat.ts`、`vue-frontend/src/views/AIChatView.vue`。
- 不改接口路径、请求体、鉴权与同步聊天路径。
