# Design

## GetChatHistory 回退流程

```
GetChatHistory(userName, sessionID)
  ├─ 内存命中 → helper.GetMessages()
  └─ 未命中 → dao.GetSessionByUserAndID(userName, sessionID)
        ├─ 不存在（含跨用户）→ CodeRecordNotFound (2009)
        ├─ 其他 DB 错误 → CodeServerBusy (4001)
        └─ 存在 → dao.GetMessagesBySessionID(userName, sessionID) → 转 History
```

归属校验复用 `ragdocument.IsNotFound` 的写法（`err == gorm.ErrRecordNotFound`）。消息查询同时带 `user_name` 条件，防御纵深。

## 角色判断

内存与数据库两条路径统一使用 `msg.IsUser`（`model.Message` 既有字段），删除 `i%2` 假设；转换收敛为包内纯函数 `toHistory(messages []*model.Message)`，便于表驱动测试。

## modelType 持久化

`model.Session` 增加：

```go
ModelType string `gorm:"type:varchar(8);default '1'" json:"model_type"`
```

写入点：`CreateSessionAndSendMessage` 与 `CreateStreamSessionOnly`（控制器补传 `req.ModelType`）。恢复点：`readDataFromDB` 先 `GetAllSessions()` 构建 `map[sessionID]modelType`，消息循环查映射，缺省 `"1"`；创建助手传 `map[string]interface{}{"username": m.UserName}`；失败 `log.Printf` 后跳过该会话。

## 风险

- 存量会话 modelType 默认 `'1'`：仅影响重启后恢复，历史行为相同，无数据迁移需求。
- `GetChatHistory` 数据库回退返回的是落库消息，与内存助手当前上下文一致（消息本就双写），无分叉。
