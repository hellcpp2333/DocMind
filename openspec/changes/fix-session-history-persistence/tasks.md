# Tasks

- [x] 1.1 `dao/session`：修正 `GetSessionsByUserName(string)` + 排序；新增 `GetSessionByUserAndID`、`GetAllSessions`、`IsNotFound`。
- [x] 1.2 `dao/message`：新增 `GetMessagesBySessionID(userName, sessionID)`。
- [x] 1.3 `service/session`：`GetChatHistory` 数据库回退 + 归属校验 + `IsUser` 角色；`GetUserSessionsByUserName` 读库取 `title`。
- [x] 1.4 `model/session.go` 加 `ModelType`；写入点与 `readDataFromDB` 恢复映射。
- [x] 1.5 新增 `service/session/session_test.go` 表驱动测试。
- [x] 2.1 `gofmt`、`go build`、`go vet`、`go test ./...`。
- [x] 2.2 `openspec validate fix-session-history-persistence --strict --no-interactive`。
- [ ] 3.1 手工验证：重启后点击旧会话能看到历史；跨用户查询返回 2009。
