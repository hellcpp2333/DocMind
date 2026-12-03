# Tasks

- [x] 1.1 `dao/ragdocument`：新增 `GetDocumentsByUser(userName, limit)`。
- [x] 1.2 `service/file`：新增 `ListRagDocuments`。
- [x] 1.3 `controller/file` + `router/file`：新增 `GET /file/list`。
- [x] 1.4 前端 `types/api.ts` + `api/document.ts`：`DocumentListResponse` 与 `listDocuments`。
- [x] 1.5 `DocumentsView` 挂载加载；`documentsStore.loadAll`；`AIChatView` 挂载调用。
- [x] 2.1 `gofmt`、`go build`、`go vet`、`go test ./...`、SFC 编译、TS 解析、StyleKit lint。
- [x] 2.2 `openspec validate document-list-api --strict --no-interactive`。
- [ ] 3.1 手工验证：刷新文档库仍能看到全部历史文档；聊天页选择器列出全部 indexed 文档（需浏览器）。
