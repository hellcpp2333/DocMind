# Why

AI 聊天页点击侧栏会话后，历史消息区域为空。根因是前端 `types/api.ts` 按 PascalCase 声明了后端返回的字段，而后端实际 JSON 为 snake_case / 不同命名：

| 接口 | 后端实际字段（model 定义） | 前端读取字段 | 结果 |
|------|---------------------------|-------------|------|
| `GET /AI/chat/history` | `history[].is_user`、`history[].content`（`model.History`） | `h.IsUser`、`h.Content` | 每条 `content` 为 `undefined`，`is_user` 恒为假 → 全部渲染为空气泡 |
| `GET /AI/chat/sessions` | `sessions[].sessionId`、`sessions[].name`（`model.SessionInfo`） | `s.title` | 标题恒为 `undefined`，退化成 `会话 <uuid>` |

TypeScript 未在编译期发现，是因为响应类型由前端自行声明，与后端 `json` tag 没有任何契约校验。

# What Changes

- `src/types/api.ts`：`HistoryItem` 改为 `{ is_user: boolean; content: string }`；`SessionItem` 改为 `{ sessionId: string; name: string }`，与后端 `json` tag 逐字对齐。
- `src/views/AIChatView.vue`：历史映射改读 `h.is_user` / `h.content`；会话标题改读 `s.name`；侧栏列表按 `sessionId` 稳定排序（后端从 map 读取，顺序每次随机）；对 `status_code 4001`（后端内存中不存在该助手）给出明确提示而非笼统的"服务繁忙"。
- 不改后端。

## Capabilities

### Modified Capabilities

- `vue-frontend-api`: 响应 DTO 字段名必须与后端 `json` tag 一致；历史与标题按实际字段渲染。

# Impact

- 修改文件：`vue-frontend/src/types/api.ts`、`vue-frontend/src/views/AIChatView.vue`。
- 不涉及路由、样式、主题或其他页面。

# 后端遗留（本次不改，单独记录）

- `GetChatHistory` 仅从进程内存读取，服务重启后未恢复的会话返回 `4001`，无数据库回退。
- `GetUserSessions` 返回 `map` 迭代结果，顺序不稳定；标题用的是 sessionId 而非数据库 `title`。
- `readDataFromDB` 恢复历史时固定用 `modelType="1"`，与用户实际使用的模型可能不一致。
