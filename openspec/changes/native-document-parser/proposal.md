# Why

当前所有上传文档统一走 MinerU 解析，但 `.txt`、`.md`、`.csv`、`.html`、`.docx`、`.pptx`、`.xlsx` 格式可以在 Go 内直接提取文本，无需调用外部服务。MinerU 仅对 PDF（尤其是扫描件、复杂排版和公式）有不可替代的解析价值。非 PDF 格式走 MinerU 导致：上传后等待时间长、云端 API 配额浪费、网络异常时所有格式均失败。

# What Changes

- 新增 `common/documentparser/native.go`，按文件扩展名将非 PDF 格式直接解析为 `ParsedDocument`，复用现有切片和索引流程。
- `.txt`、`.md`、`.csv` 直接读取 UTF-8 文本内容，构建单页 `ParsedDocument`。
- `.html` 使用 `golang.org/x/net/html`（已有间接依赖）提取可见文本和标题层级。
- `.docx` 使用标准库 `archive/zip` + `encoding/xml` 解析 `word/document.xml` 提取段落和标题文本。
- `.pptx` 解析 `ppt/slides/slide*.xml` 提取每页幻灯片文本。
- `.xlsx` 解析 `xl/sharedStrings.xml` 和 `xl/worksheets/sheet*.xml` 提取单元格文本并按行组装。
- `.pdf` 继续走 MinerU 在线或本地解析流程，不改变现有 PDF 处理链路。
- 上传时按扩展名自动选择解析路径，无需用户配置或额外参数。

## Capabilities

### New Capabilities

- `native-document-parser`: 非 PDF 格式在 Go 内直接提取文本并生成 `ParsedDocument`，不依赖外部服务。

### Modified Capabilities

- `rag-document-ingestion`: 后台摄取按扩展名分流——PDF 走 MinerU，非 PDF 走原生解析。

# Impact

- 新增文件：`common/documentparser/native.go`、`common/documentparser/native_test.go`。
- 修改文件：`common/documentparser/mineru.go`（拆出 `ParseByExtension` 路由函数）、`service/file/file.go`（调用路由函数替代直接调用 MinerU）。
- 不新增第三方依赖；`golang.org/x/net/html` 已为间接依赖。
- 不改变 HTTP 接口、配置结构、Kafka Topic 或数据库表。
