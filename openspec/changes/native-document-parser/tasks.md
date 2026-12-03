# Tasks

## 1. 原生解析器

- [x] 1.1 新增 `common/documentparser/native.go`，实现 `.txt`、`.md`、`.csv`、`.html`、`.docx`、`.pptx`、`.xlsx` 的文本提取。
- [x] 1.2 实现 `ParseByExtension` 路由函数：`.pdf` 走 MinerU，其余走原生解析。

## 2. 服务层接入

- [x] 2.1 修改 `service/file/file.go` 后台摄取流程：调用 `ParseByExtension` 替代直接调用 MinerU `Parse`。
- [x] 2.2 `.pdf` 保持现有 OSS 签名 URL → MinerU 流程；非 PDF 直接使用内存中的原始字节。

## 3. 测试

- [x] 3.1 测试 `.txt`、`.md`、`.csv` 文本提取。
- [x] 3.2 测试 `.html` 可见文本提取（不含脚本和样式）。
- [x] 3.3 测试 `.docx`、`.pptx`、`.xlsx` 文本提取（使用最小构造的 Office Open XML 文件）。
- [x] 3.4 测试不支持的扩展名返回显式错误。
- [x] 3.5 运行 `gofmt`、`go test`、`go build`、`go vet`。

## 4. OpenSpec 校验

- [x] 4.1 运行 `openspec validate native-document-parser --strict --no-interactive`。
