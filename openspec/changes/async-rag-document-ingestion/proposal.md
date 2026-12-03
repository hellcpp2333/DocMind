# Why

`POST /api/v1/file/upload` 目前同步等待 OSS、MinerU、Embedding 和 Milvus 全流程完成。MinerU 解析耗时不可控，客户端会长时间停留在“发送中”，并在任一外部服务异常时收到统一的 `4001 服务繁忙`。文档失败原因、重试状态和处理进度也缺少可观测接口。MinerU 需要同时保留在线 API 与后续本地部署的接入方式。

# What Changes

- 上传接口只执行输入校验、SHA-256 去重、OSS 保存、MySQL 元数据写入和 Kafka 投递，并立即返回每个文档的 `processing` 状态。
- 新增 RAG 文档 Kafka Topic 和 Consumer Group；后台消费者按文档 ID 执行 MinerU 解析、切片、Embedding 和 Milvus 写入，成功后标记 `indexed`，失败后标记 `failed`。
- Kafka 投递失败时将文档标记为 `failed`，并保留具体失败阶段日志；不记录 API Token、API Key、Authorization 或 OSS 签名 URL。
- 新增按用户和文档 ID 查询处理状态的接口，跨用户访问按记录不存在处理。
- `failed` 文档允许重新上传触发处理；`indexed` 文档继续按内容去重拒绝，避免重复写入 Milvus。
- MinerU 配置新增 `mode`，取值为 `online` 或 `local`；`online` 使用现有批量解析 API，`local` 预留统一解析接口，后续仅需扩展 `common/documentparser`。
- 复用现有 `kafka-go` 依赖和标准库 HTTP，不引入新依赖，不改变聊天消息 Kafka 链路。

## Capabilities

### New Capabilities

- `rag-document-async-ingestion`: 通过 Kafka 异步摄取 RAG 文档，保证状态流转和幂等处理。
- `rag-document-status`: 按当前用户和文档 ID 查询处理状态。
- `mineru-parser-deployment`: 支持 MinerU 在线与本地部署模式配置，隔离部署差异。

### Modified Capabilities

- `rag-document-ingestion`: 上传接口从同步完成摄取改为接收文档并触发异步摄取。

# Impact

- API：`POST /api/v1/file/upload` 改为立即返回接收结果；新增文档状态查询接口。
- 配置：`config/config.go`、`config/config.example.toml` 增加 MinerU `mode` 和 RAG 文档 Kafka Topic/Group 配置。
- Kafka：`common/kafka` 增加文档消息编解码和独立 Publisher/Consumer 生命周期；聊天消息配置和行为保持不变。
- 服务与接口：`service/file` 拆分接收与后台摄取，`controller/file`、`router/file.go` 增加状态接口。
- 数据访问：`dao/ragdocument` 增加按用户和文档 ID 查询，状态更新保持显式失败。
- 数据表：`rag_documents` 不新增字段，继续使用 `processing`、`indexed`、`failed`。