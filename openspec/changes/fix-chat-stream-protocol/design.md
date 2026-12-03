# Design

## SSE 协议约定（修复后）

| 帧 | 格式 | 说明 |
|----|------|------|
| 会话绑定 | `data: {"sessionId": "…"}\n\n` | 仅新会话流首帧 |
| 正文 | 多行 `data:`，行间换行即内容换行 | 按 `\n\n` 分帧后同帧拼接 |
| 错误 | `data: {"error": "…"}\n\n` | 前端 toast 并结束光标 |
| 结束 | `data: [DONE]\n\n` | 不变 |

## 后端回调

```go
cb := func(msg string) {
    // SSE 事件以空行结束；内容换行转义为多行 data: 行，避免破坏帧边界。
    _, err := writer.Write([]byte("data: " + strings.ReplaceAll(msg, "\n", "\ndata: ") + "\n\n"))
    …
}
```

## 前端解析

```ts
// 同帧多行 data: 拼接为完整 payload
const payload = dataLines.join('\n')
if (payload === '[DONE]') return
if (expectsSessionId && !gotContent) { /* 尝试 sessionId 帧 */ }
if (isErrorFrame(payload)) { handlers.onError(message); return }
handlers.onChunk(payload)
```

`expectsSessionId` 由调用方按路径传入（`send-stream-new-session` 为 true）；收到首个非 sessionId 数据帧后不再尝试解析，避免吞掉 JSON 正文。

## 风险

- 旧前端（若有）不识别多行 data 拼接：仅本项目自用前端，同步变更无兼容负担。
- `[DONE]` 帧前后语义不变。
