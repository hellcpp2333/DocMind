# Why

`GET /api/v1/file/status/:document_id` 使用路径参数传递文档 ID，与项目既有 API 风格不一致。项目现有接口统一采用「动作名 + 查询参数」形式，例如 `GET /api/v1/AI/chat/tts/query?task_id=xxx` 和 `GET /api/v1/AI/chat/history?session_id=xxx`。路径参数风格会导致前端调用时容易误带占位符冒号（实际已出现 `/status/:375fcc61-...` 的错误调用），且同一项目内两种资源定位方式并存，降低可读性。

# What Changes

- 将 `GET /api/v1/file/status/:document_id` 改为 `GET /api/v1/file/query?document_id=xxx`，与 `/chat/tts/query?task_id=` 保持一致。
- 控制器从 `c.Query("document_id")` 读取参数，空值返回 `CodeInvalidParams`。
- 控制器函数 `GetRagDocumentStatus` 重命名为 `QueryRagDocument`，与 `QueryTTSTask` 命名风格一致。
- 服务层函数 `GetRagDocumentStatus` 同步重命名为 `QueryRagDocumentStatus`。
- 保留 JWT 鉴权、按当前用户限定查询范围、跨用户按记录不存在处理的行为不变。

## Capabilities

### Modified Capabilities

- `rag-document-status`: 状态查询接口从路径参数改为查询参数，端点路径从 `/status/:document_id` 改为 `/query`。

# Impact

- API：`GET /api/v1/file/status/:document_id` 变更为 `GET /api/v1/file/query?document_id=xxx`，为破坏性路径变更。
- 修改文件：`router/file.go`、`controller/file/file.go`、`service/file/file.go`。
- 不改变请求/响应 JSON 结构、数据库结构和 Kafka 链路。
