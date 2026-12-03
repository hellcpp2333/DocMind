# Why

前端每次发送消息都返回 `2001 请求参数错误`，AI 回复永远不出现。根因在 `AIChatView.send()` 的执行顺序：

```ts
const question = inputMessage.value.trim()
inputMessage.value = ''            // 先清空输入框
…
const body = requestBody()         // requestBody 内部再读 inputMessage.value.trim() → 空串
```

`requestBody()` 从已清空的输入框取值，`question` 恒为空串；后端 `ChatSendRequest`/`CreateSessionAndSendMessageRequest` 的 `question` 带 `binding:"required"`，绑定失败返回 `2001`。该缺陷自聊天页首次实现即存在，流式与同步路径均命中。

# What Changes

- `requestBody` 改为接收 `question: string` 参数，不再读取输入框状态；调用点改为 `requestBody(question)`。
- 不改其他逻辑；历史加载、文档范围、流式解析均不动。

## Capabilities

### Modified Capabilities

- `vue-frontend-pages`: 发送请求体必须使用发送时刻捕获的问题文本。

# Impact

- 修改文件：`vue-frontend/src/views/AIChatView.vue`（两处）。
