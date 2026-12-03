# Design

## 端点对照

| 现有风格 | 变更前 | 变更后 |
|---------|--------|--------|
| `GET /AI/chat/tts/query?task_id=` | `GET /file/status/:document_id` | `GET /file/query?document_id=` |

## 参数读取

控制器统一使用 `c.Query("document_id")` 读取并 `strings.TrimSpace` 处理，与 `QueryTTSTask` 读 `task_id` 的方式一致。

## 命名对齐

| 层 | 变更前 | 变更后 |
|----|--------|--------|
| 路由 | `r.GET("/status/:document_id", ...)` | `r.GET("/query", ...)` |
| 控制器 | `GetRagDocumentStatus` | `QueryRagDocument` |
| 服务 | `GetRagDocumentStatus` | `QueryRagDocumentStatus` |

## 风险

- 路径变更为破坏性变更，已有前端调用需同步修改。
