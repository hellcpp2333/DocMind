# Why

会话历史与列表存在三个数据正确性问题：
1. `service.GetChatHistory` 只从进程内存（AIHelperManager）读取，服务重启后若 `readDataFromDB` 未覆盖该会话，接口永远返回 `4001 服务繁忙`，无数据库回退。
2. `service.GetUserSessionsByUserName` 把 sessionId 当标题返回（`Title: session`），数据库 `sessions.title` 中存的首个问题从未被使用；且列表来自 Go map 迭代，顺序随机。
3. `main.readDataFromDB` 恢复历史时固定 `modelType="1"`，RAG/MCP 会话重启后静默变成普通模型；且传空 config，若 modelType 为 `"2"`，`NewRAGModel` 会因缺 `username` 直接失败导致启动中断。
另有连带缺陷：`GetChatHistory` 内存路径用 `i%2==0` 猜测角色，忽略 `model.Message.IsUser` 字段；`dao/session.GetSessionsByUserName(UserName int64)` 参数类型与 `user_name varchar` 不匹配且无调用方。

# What Changes

- `dao/session`：修正 `GetSessionsByUserName(string)` 并按 `created_at desc` 排序；新增 `GetSessionByUserAndID`（用户+ID 限定查询）与 `IsNotFound`；新增 `GetAllSessions` 供启动恢复读取 modelType。
- `dao/message`：新增 `GetMessagesBySessionID(userName, sessionID)`，按 `created_at asc` 排序，沿用 `GetAllMessages` 的判空风格。
- `service/session.GetChatHistory`：内存命中优先；未命中回退数据库，先经 `GetSessionByUserAndID` 校验归属（跨用户按 `2009` 处理），再按会话读取消息；角色判断改用 `msg.IsUser`。
- `service/session.GetUserSessionsByUserName`：改为读数据库会话表，返回真实 `title`，顺序稳定。
- `model.Session` 新增 `ModelType varchar(8) default '1'`，由 AutoMigrate 自动加列；`CreateSessionAndSendMessage`、`CreateStreamSessionOnly`（含控制器传参）写入实际 modelType。
- `main.readDataFromDB`：先读会话表构建 `sessionID → modelType` 映射，按映射恢复；RAG 恢复时传入 `username` config；单个助手创建失败改为记录日志并跳过，不再中断启动。
- 前端无需改动：`4001` 提示与 `name` 字段读取已就位。

## Capabilities

### Modified Capabilities

- `session-history`: 历史读取增加数据库回退与归属校验；会话列表返回数据库标题；恢复流程使用持久化的 modelType。

# Impact

- 修改文件：`dao/session/session.go`、`dao/message/message.go`、`service/session/session.go`、`model/session.go`、`main.go`、`controller/session/session.go`（仅 `CreateStreamSessionOnly` 传参一行）。
- 新增测试：`service/session/session_test.go`（历史转换纯函数，沿用现有表驱动风格）。
- 数据库：AutoMigrate 自动加列，存量会话 `model_type` 为默认 `'1'`，与历史行为一致。
