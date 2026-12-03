# Tasks

## 1. 配置与消息契约

- [x] 1.1 在 `config/config.go` 增加 RAG 文档 Kafka Topic、Consumer Group 配置，并纳入 `Config.Validate()`。
- [x] 1.2 在 MinerU 配置中增加 `mode`，仅允许 `online` 和 `local`，更新 `config/config.example.toml`。
- [x] 1.3 在 `common/kafka` 增加文档消息编码、解码和字段校验，消息仅携带 `document_id`。

## 2. 文档服务

- [x] 2.1 在 `dao/ragdocument` 增加按用户和文档 ID 查询方法。
- [x] 2.2 将 `service/file` 拆分为上传接收和后台摄取流程。
- [x] 2.3 实现 Kafka 投递失败时标记 `failed`，并保留逐文件错误结果。
- [x] 2.4 实现后台 MinerU、切片、Embedding、Milvus 和状态更新流程。
- [x] 2.5 实现 `indexed` 幂等跳过、`processing` 正常摄取和 `failed` 显式重试规则。

## 3. Kafka 生命周期

- [x] 3.1 增加 RAG 文档消息 Handler，处理失败时标记文档并确认消息。
- [x] 3.2 在 `main.go` 初始化、启动和关闭 RAG 文档 Publisher 与 Consumer。
- [x] 3.3 保持现有聊天消息 Publisher、Consumer 和配置行为不变。

## 4. HTTP 接口

- [x] 4.1 上传接口立即返回逐文档 `processing` 结果。
- [x] 4.2 新增 `GET /api/v1/file/status/:document_id`，沿用 JWT 鉴权和统一响应。
- [x] 4.3 保留 multipart `file` 字段、单文件 `document_url` 兼容字段和现有响应结构。
- [x] 4.4 状态查询按当前用户限定范围，跨用户文档按不存在处理。

## 5. 测试与验证

- [ ] 5.1 增加文档消息编码、解码和非法字段测试。
- [ ] 5.2 增加服务层接收、去重、投递失败、幂等和后台失败测试。
- [ ] 5.3 增加上传和状态接口测试，覆盖鉴权、跨用户和参数错误。
- [x] 5.4 运行 `gofmt`、`go test`、`go build`、`go vet` 和 OpenSpec strict 校验。