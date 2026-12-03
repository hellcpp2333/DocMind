# DocMind

基于 RAG 的知识库对话平台：上传多格式文档，自动解析、切片并向量化入库，聊天时按用户与文档范围检索，结合百炼重排生成引用内容的回答。

## 功能特性

- **多文档 RAG**：支持 `.txt` / `.md` / `.csv` / `.html` / `.docx` / `.pptx` / `.xlsx` 原生解析，PDF 走 MinerU；文档入库 Milvus 向量检索
- **异步摄取**：上传即返回 `processing`，Kafka 后台完成解析 → 切片 → Embedding → 索引；`GET /file/query` 轮询状态，`GET /file/list` 拉取文档列表
- **聊天**：同步与 SSE 流式两种模式；`modelType` 可选普通模型 / RAG / MCP；支持按 `document_ids` 限定检索范围
- **Markdown 渲染**：`marked` + `DOMPurify` 安全渲染，代码块、表格、链接样式适配明暗主题
- **TTS**：消息朗读，百度异步语音合成，Access Token 缓存降低延迟
- **图像识别**：ONNX Runtime MobileNetV2 图像分类
- **前端**：Vue 3 + TypeScript + Tailwind，StyleKit「Notion 风格」规范，明暗双主题

## 技术栈

| 层 | 技术 |
|----|------|
| 后端 | Go 1.26 / Gin / GORM |
| 前端 | Vue 3 / TypeScript / Vite / Pinia / Vue Router / Tailwind CSS / axios |
| 向量库 | Milvus 2.4+（REST v2） |
| 消息队列 | Kafka（segmentio/kafka-go），聊天持久化与文档摄取各独立 Topic |
| 存储 | MySQL（业务数据）/ Redis（验证码、缓存）/ 阿里云 OSS（文档对象） |
| AI | 百炼（Embedding / Rerank / LLM，OpenAI 兼容协议）/ MinerU（PDF 解析）/ 百度语音合成 |
| 推理 | onnxruntime-go（MobileNetV2） |

## 目录结构

```
├── main.go                  # 启动编排：基础设施初始化、双 Kafka 消费者、HTTP 服务
├── config/                  # TOML 加载、校验、示例配置
├── controller/              # HTTP 处理器（user / session / file / tts / image）
├── service/                 # 业务编排（user / session / file / image）
├── dao/                     # GORM 数据访问（user / session / message / ragdocument）
├── router/                  # 路由注册，file 组挂 JWT 中间件
├── middleware/jwt/          # Bearer Token 鉴权
├── model/                   # GORM 模型与响应 DTO
├── common/                  # kafka / milvus / alioss / redis / mysql / aihelper / tts / rerank / documentparser / chunker / onnx 图像
├── utils/                   # 校验与转换工具
├── openspec/                # 变更提案与规格工件
└── vue-frontend/            # 前端工程（独立 npm 项目）
```

## 快速开始

### 依赖

- Go 1.26、Node.js 20+
- MySQL 8、Redis 7
- Kafka（含 ZooKeeper/KRaft）
- Milvus 2.4+（独立部署，依赖 etcd 与 MinIO）
- 阿里云 OSS Bucket（文档存储）

### 模型准备

图像识别需要 ONNX 模型与推理运行库（不入库，体积大）：

1. 下载 [MobileNetV2 ONNX](https://github.com/onnx/models) 与 ImageNet 标签文件，放入 `models/`
2. 下载 [onnxruntime-go](https://github.com/yalue/onnxruntime_go) 对应平台的运行库，按 `config.example.toml` 的 `sharedLibraryPath` 配置

### 后端

```bash
copy config\config.example.toml config\config.toml   # 填入真实密钥后再启动
go run main.go                                        # 默认监听 :9090
```

首次启动 AutoMigrate 自动建表；`rag_documents` 集合不匹配时自动 Drop 重建。

### 前端

```bash
cd vue-frontend
npm install
npm run dev        # http://localhost:8080，/api 代理到 localhost:9090/api/v1
npm run typecheck  # vue-tsc --noEmit
```

## 配置

所有配置集中在 `config/config.toml`（**含密钥，已加入 .gitignore**）。关键段落：

| 段 | 用途 |
|----|------|
| `[mysqlConfig]` / `[redisConfig]` | 业务存储 |
| `[kafkaConfig]` / `[ragDocumentKafkaConfig]` | 聊天消息与文档摄取两个独立 Topic |
| `[ossConfig]` | 文档对象存储（AccessKey 需最小权限） |
| `[milvus]` | 地址、Collection、维度、TopK/TopN |
| `[mineru]` | `mode = "online"`；`local` 为预留，当前显式不支持 |
| `[ragModelConfig]` | Embedding / 聊天模型（DashScope 兼容协议） |
| `[ragRerank]` | 百炼重排，`failurePolicy` 控制失败降级 |
| `[voiceServiceConfig]` | 百度语音合成凭据 |

## API 摘要

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/user/register` / `login` / `captcha` | 注册（邮箱验证码）与登录 |
| GET | `/api/v1/AI/chat/sessions` / `history` | 会话列表 / 内存与数据库回退的历史 |
| POST | `/api/v1/AI/chat/send-new-session` / `send` | 同步聊天 |
| POST | `/api/v1/AI/chat/send-stream-new-session` / `send-stream` | SSE 流式聊天 |
| POST | `/api/v1/AI/chat/tts`，GET `…/tts/query` | 异步语音合成与轮询 |
| POST | `/api/v1/file/upload` | 多文件上传，立即返回 `processing` |
| GET | `/api/v1/file/query` / `list` | 单文档状态 / 用户文档列表 |
| POST | `/api/v1/image/recognize` | 图像分类 |

统一响应：`{ "status_code": 1000, "status_msg": "success", … }`；业务错误码见 `common/code`。

## 安全说明

- 真实密钥只存在于本地 `config/config.toml`，禁止提交；仓库提供 `config/config.example.toml`
- OSS AccessKey 建议使用仅授予目标 Bucket 读写权限的 RAM 子账号
- 模型返回内容经 DOMPurify 消毒后渲染；用户消息不渲染 Markdown
- 日志不输出 Token、API Key、Authorization 与 OSS 签名 URL
