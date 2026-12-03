# Design

## 解析路由

按扩展名分流，PDF 之外的格式全部走原生解析：

```
ParseByExtension(filename, content, contentType)
  ├── .pdf  → MinerU Client.Parse(URL)  // 保持现有流程不变
  └── 其他  → NativeParser.Parse(content) // 直接解析
```

`.pdf` 在上传时已上传 OSS，MinerU 需要签名 URL 获取文件；非 PDF 格式内容已在内存中（HTTP 层已读取），直接解析无需再次从 OSS 下载。

## ParsedDocument 复用

原生解析输出与 MinerU 相同的 `ParsedDocument` 结构：
- `.txt` / `.md` / `.csv`：单页，`ContentType` 为 `text/plain`
- `.html`：单页，`ContentType` 为 `text/html`，剥离脚本和样式标签
- `.docx`：按段落拆页或单页，`ContentType` 为 `text/plain`
- `.pptx`：按幻灯片拆页，`PageNumber` 对应 slide 序号
- `.xlsx`：按工作表拆页，`PageNumber` 对应 sheet 序号

切片器 `chunker.Split` 和 Milvus 索引流程不变。

## Office Open XML 解析

使用 `archive/zip` 打开文件流，按路径定位内部 XML 文件：
- `.docx`：`word/document.xml` → 提取 `<w:t>` 文本节点
- `.pptx`：`ppt/slides/slide{N}.xml` → 提取 `<a:t>` 文本节点
- `.xlsx`：`xl/sharedStrings.xml` → 提取共享字符串表；`xl/worksheets/sheet{N}.xml` → 提取 `<v>` 值并引用共享字符串

不解析样式、图片、超链接和公式，仅提取可检索文本。

## 风险

- `.xlsx` 单元格文本可能稀疏（大量空单元格），按非空单元格以制表符连接同行。
- 加密或损坏的 Office 文件解压失败时返回显式错误并标记文档 `failed`。
