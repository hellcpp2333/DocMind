# Design

## 接口

```
GET /api/v1/file/list?limit=100
→ { status_code: 1000, status_msg: "success", documents: [ { document_id, file_name, document_url, status } ] }
```

- 鉴权沿用 JWT；`userName` 从上下文读取，不从参数传入。
- `limit` 校验：`<=0` 取默认 100，`>200` 截断为 200；非法数字按默认处理。
- 响应复用 `RAGDocumentInfo`，与上传接口逐文档结构一致，前端类型可共用。

## 前端联动

```
DocumentsView onMounted → listDocuments() → 预填 rows，processing 行 schedulePoll
AIChatView onMounted   → documentsStore.loadAll() → 选择器列出全部 indexed 文档
```

`documentsStore.upsert` 既有去重逻辑复用；`loadAll` 幂等。

## 风险

- 大文档量用户列表长度受 limit 上限约束；超出部分按时间倒序截断，可接受。
- `failed` 历史记录会出现在列表中（真实状态），与上传页"重复内容仅拒绝非 failed"语义一致。
