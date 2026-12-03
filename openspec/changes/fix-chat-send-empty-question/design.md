# Design

```ts
// 变更前：requestBody 从已清空的输入框读取 → question 恒为空 → 2001
function requestBody() {
  return { question: inputMessage.value.trim(), … }
}

// 变更后：send() 已捕获 question，显式传入
function requestBody(question: string) {
  return { question, modelType: selectedModel.value, … }
}
const body = requestBody(question)
```

## 验证

- SFC 编译、TS 解析、StyleKit lint 离线通过。
- 手工验证：发送消息不再出现 2001，AI 回复正常显示（需浏览器）。
