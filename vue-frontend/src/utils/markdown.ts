// Markdown 渲染管线：marked 解析 → DOMPurify 消毒 → 安全 HTML。
// 模型回复含标题、列表、代码块等语法，禁止未消毒直接注入。
import DOMPurify from 'dompurify'
import { marked } from 'marked'

// 模块加载时注册一次链接加固钩子：外链新窗口打开并隔离 opener。
DOMPurify.addHook('afterSanitizeAttributes', (node) => {
  if (node.tagName === 'A') {
    node.setAttribute('target', '_blank')
    node.setAttribute('rel', 'noopener noreferrer')
  }
})

// renderMarkdown 将 Markdown 源文本转换为消毒后的 HTML。
// async:false 使 marked.parse 同步返回 string（类型为 string | Promise<string>）。
export function renderMarkdown(source: string): string {
  const html = marked.parse(source ?? '', { gfm: true, breaks: true, async: false })
  return DOMPurify.sanitize(html)
}
