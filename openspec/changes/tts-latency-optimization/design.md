# Design

## 后端令牌缓存

```go
var (
    tokenMu      sync.RWMutex
    cachedToken  string
    tokenExpires time.Time
)

// 到期前 5 分钟刷新；expires_in 缺失（<=0）时不缓存，保持无状态行为。
```

- 读取走 RLock 快速路径；未命中再远程换取并写缓存。
- 缓存为包级共享，`NewTTSService` 仍无状态；结构体注释去掉"不缓存 Access Token"。
- `tokenResp` 增加 `ExpiresIn float64 \`json:"expires_in"\``。

## 前端轮询节奏

```
创建任务 → 等 1s → 轮询（每 2s，最多 45 次）→ Success 播放
```

与文档状态轮询的节奏约定一致（先快后稳，显式上限）。

## 风险

- 上游令牌提前失效（极少）：下次换取自动覆盖，无持久化状态需要清理。
- 现有测试 mock 无 `expires_in`：按设计不缓存，现有用例预期不变。
