# Tasks

- [x] 1.1 修改 `router/file.go`：路由改为 `GET /query`，处理器改为 `file.QueryRagDocument`。
- [x] 1.2 修改 `controller/file/file.go`：函数重命名为 `QueryRagDocument`，从 `c.Query("document_id")` 读取参数。
- [x] 1.3 修改 `service/file/file.go`：函数重命名为 `QueryRagDocumentStatus`。
- [x] 2.1 运行 `gofmt`、`go test`、`go build`、`go vet`。
- [x] 2.2 运行 `openspec validate file-api-style-consistency --strict --no-interactive`。
