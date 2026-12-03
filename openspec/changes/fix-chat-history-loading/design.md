# Design

## 字段对齐

```ts
// 之前（错）
export interface HistoryItem { IsUser: boolean; Content: string }
export interface SessionItem { sessionId: string; title: string }

// 之后（与 model.History / model.SessionInfo 的 json tag 一致）
export interface HistoryItem { is_user: boolean; content: string }
export interface SessionItem { sessionId: string; name: string }
```

## 视图映射

```ts
sessions.value = (res.sessions ?? [])
  .map((s) => ({ id: String(s.sessionId), title: s.name || `会话 ${s.sessionId}` }))
  .sort((a, b) => a.id.localeCompare(b.id))   // 后端 map 顺序随机，前端做稳定排序

messages.value = (res.history ?? []).map((h) => ({ id: ++messageSeq, role: h.is_user ? 'user' : 'assistant', content: h.content }))
```

## 4001 处理

`ApiError.statusCode === 4001` 时提示「该会话历史已不在服务内存中，请重新提问」，并保留空状态，不弹"服务繁忙"。

## 验证

- `vue-tsc --noEmit` 通过。
- StyleKit lint 对改动后的模板类名通过（模板未改类名，仅改绑定表达式）。
- 手工：登录 → 聊天页 → 点击任一历史会话 → 消息按用户/助手交替渲染，标题为首个问题。
