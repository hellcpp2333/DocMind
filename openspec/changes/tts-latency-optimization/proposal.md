# Why

TTS 合成链路存在两处人为延迟：
1. 后端 `TTSService.GetAccessToken` **每次创建/查询任务都远程换取令牌**（代码注释明确"不缓存"），而百度令牌有效期约 30 天。每条消息朗读至少多一次往返（约 0.5-1s），轮询 N 次就是 N 次多余请求。
2. 前端 `playTTS` 创建任务后**固定等待 5 秒**才开始首次轮询，之后每 2 秒轮询一次。百度异步合成本身通常 1-3 秒完成，固定等待让最短路径也变成 5 秒以上。

# What Changes

- `common/tts`：新增包级 Access Token 缓存（`sync.RWMutex` + 过期时间），令牌在到期前 5 分钟内复用；上游响应带 `expires_in` 才缓存，缺失则维持每次换取（保证现有 httptest 用例行为不变）；令牌响应结构增加 `expires_in` 解析。`TTSService` 注释同步更新。
- `AIChatView.playTTS`：删除固定 5 秒等待，首次轮询提前到 1 秒，之后每 2 秒一次，上限从 30 次提高到 45 次（约 90 秒，覆盖长文本合成）。
- `common/tts/tts_test.go`：新增缓存命中用例（mock 返回 `expires_in`，断言第二次创建不再请求 /token）。

## Capabilities

### Modified Capabilities

- `tts-latency`: 令牌复用与轮询节奏优化，最短合成路径从 5s+ 降到约 1-2s。

# Impact

- 修改文件：`common/tts/tts.go`、`common/tts/tts_test.go`、`vue-frontend/src/views/AIChatView.vue`。
- 不改 HTTP 接口与响应结构；不改变任务创建/查询协议。
