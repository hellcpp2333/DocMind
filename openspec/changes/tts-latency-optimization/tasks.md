# Tasks

- [x] 1.1 `common/tts/tts.go`：包级令牌缓存 + `expires_in` 解析 + 到期前刷新。
- [x] 1.2 `common/tts/tts_test.go`：缓存命中用例；确认现有用例不回归。
- [x] 1.3 `AIChatView.playTTS`：去掉 5s 固定等待，1s 首轮询 / 2s 间隔 / 45 次上限。
- [x] 2.1 `gofmt`、`go test ./common/tts ./service/session`、`go build`、`go vet`。
- [x] 2.2 SFC 编译与 TS 解析离线检查。
- [x] 2.3 `openspec validate tts-latency-optimization --strict --no-interactive`。
- [ ] 3.1 手工验证：朗读从点击到出声明显变快（需浏览器）。
