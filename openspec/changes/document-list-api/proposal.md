# Why

文档库页只展示"本次会话内上传"的文档，刷新或重启后列表为空；聊天页的文档范围选择器因此也只能看到本次上传的 `indexed` 文档，用户手动输入 document_id 兜底体验差。根因：后端没有"按用户列出文档"的接口，`dao/ragdocument` 只有 `FindByUserAndHash` / `CountByIDs` 等点查函数。

# What Changes

- `dao/ragdocument`：新增 `GetDocumentsByUser(userName string, limit int)`，按 `created_at desc` 排序（GORM 软删除自动过滤），沿用现有判空风格。
- `service/file`：新增 `ListRagDocuments(userName string)`，转换为 `[]model.RAGDocumentInfo`（复用 `DocumentURLByID` 之外的存量 `Source` 字段）。
- `controller/file`：新增 `ListRagDocuments` 处理器与 `DocumentListResponse`（`documents` 字段复用既有逐文档结构）；`limit` 走 query 参数，默认 100、上限 200。
- `router/file`：`r.GET("/list", file.ListRagDocuments)`，沿用动作名 + 查询参数风格。
- 前端 `api/document.ts`：新增 `listDocuments(limit?)`。
- `DocumentsView`：挂载时拉取列表预填 `rows`，`processing` 状态的行自动进入轮询。
- `stores/documents.ts`：新增 `loadAll()`，AIChatView 挂载时调用；聊天页文档范围选择器显示全部 `indexed` 文档（手动输入框保留为兜底）。

## Capabilities

### New Capabilities

- `document-list`: 按用户列出文档的接口与前端列表/范围联动。

### Modified Capabilities

- `vue-frontend-pages`: 文档库与聊天页加载用户全部文档。

# Impact

- 后端：`dao/ragdocument/repository.go`、`service/file/file.go`、`controller/file/file.go`、`router/file.go`。
- 前端：`api/document.ts`、`types/api.ts`、`stores/documents.ts`、`views/DocumentsView.vue`、`views/AIChatView.vue`。
- 不改上传协议、表结构与其他模块。
