---
name: go-notify-dev
description: >-
  Modify, extend, or fix the go-notify library (Channel with failover, sms /
  mail / push providers, redacting log sinks). Use when the user asks to change
  go-notify itself or a notification defect traces back to it. Not for writing
  demo-* business code that merely sends notifications.
---

# go-notify 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- Config 注入；无 viper / 不读 env / 无 Fatal / 无单例。
- failover 仅在 `ErrNotAccepted` 时切换；日志脱敏不可放松。
- 阿里云签名用 `go-alibaba/aliyun/signer`，不自实现。
- 行为变更写 CHANGELOG 并提醒人打 tag；不碰应用侧 go.mod。

## 流程

1. 读 doc.go + `go doc ./<sub>`。
2. 实现 + 测试（mock/fake，错误信息不含 PII 和密钥）。
3. 同步 doc.go / example_test.go / CHANGELOG.md。
4. `go build ./... && go test -race ./...`。
