# Design

## 现有约定

- 配置沿用 `config` 包中的 TOML 结构体、小驼峰 tag 和 `Config.Validate()` 显式校验。
- 路由沿用 `router` 包注册函数和 JWT 中间件；控制器只做参数读取与统一响应。
- 响应继续使用 `controller.Response`、`status_code`、`status_msg` 和 `code.Code...`。
- 服务层负责业务编排，DAO 只封装 GORM 查询，公共客户端放在 `common`。
- 日志继续使用 `log`/`log.Printf`，禁止输出 Token、API Key、Authorization 和签名 URL。
- 测试优先使用标准库和 `httptest.Server`，不引入 mock 框架。

## 目标流程

```text
POST /api/v1/file/upload
  -> JWT userName
  -> multipart 校验
  -> SHA-256 去重
  -> OSS 保存
  -> MySQL processing
  -> Kafka 投递
  -> 返回 processing

Kafka Consumer
  -> 读取 document_id
  -> MySQL 查询文档
  -> indexed：确认消息
  -> processing/failed：执行摄取
  -> MinerU 解析
  -> Chunker 切片
  -> Embedding
  -> Milvus 写入
  -> MySQL indexed/failed
```

## 关键决策

- 上传接收拆分为 `AcceptRagFiles`，后台处理拆分为 `IngestRagDocument`，避免单个函数同时承担 HTTP 生命周期和长耗时任务。
- Kafka 消息只包含 `document_id`，后台通过 MySQL 读取用户、来源、文件名和哈希，避免把文件内容或签名 URL 放入消息。
- RAG 文档使用独立 Topic 和 Consumer Group；现有聊天 Kafka 配置、Publisher 和 Consumer 行为不变。
- 消费前检查状态：`indexed` 直接确认消息；`processing` 执行摄取；`failed` 仅在显式重试消息来源下执行，避免历史失败消息反复重写。
- 解析、切片、Embedding、Milvus 或状态更新失败时，文档标记为 `failed`，日志包含阶段和错误；不把部分切片标记为 `indexed`。
- 状态接口按 `user_name + document_id` 查询，跨用户访问返回记录不存在，避免暴露其他用户文档存在性。
- MinerU 使用统一解析入口和 `mode` 配置。`online` 保持现有 API；`local` 仅校验配置并返回明确的未支持错误，待本地协议确定后在 `common/documentparser` 增加真实客户端，不伪造协议。

## 上传问题修复

- 上传前统一校验所有文件的扩展名、MIME、文件头、单文件大小、数量和总大小，避免部分文件已写 OSS 后才发现请求非法。
- 同批文件逐个接收，单个文件失败不影响其他文件；接口返回逐文件结果，不再因全部未索引而吞掉具体结果。
- 内容哈希仅对同一用户去重；`failed` 记录允许重新上传触发处理，`indexed` 记录继续拒绝重复内容。
- Kafka 投递失败时将对应文档标记为 `failed`，接口仍返回接收结果和错误信息，不再统一转换为 `4001`。