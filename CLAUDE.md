# go-notify AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-notify`：统一通知 `Channel`（failover + 脱敏日志 sink），子包 `sms` / `mail` / `push` 提供各渠道 provider。
- 唯一的 go-* 依赖：`go-alibaba/aliyun/signer`（阿里云 RPC 签名，零依赖嵌套 module）。厂商 SDK 一律不引入，走标准库 `net/http` / `net/smtp`。

## Commands

```bash
go build ./... && go test -race ./...
go doc ./sms
```

## 设计约束（doc.go 为事实源）

- Config 注入；无 viper / 不读环境变量 / 无 `log.Fatal` / 无包级单例；`New*` 返回接口。
- failover 只在 `ErrNotAccepted` 时切换下一渠道；可能已受理的发送错误原样返回。
- 日志 sink 会脱敏 subject/body/meta/headers/token；库内**不出现环境名**（production/staging 等）：`NewLogChannel`/`NewLogSender`/`NewLogMailer` 无环境参数，是否允许由调用方决定（环境概念属于应用框架，不属于开源库）。
- SMTP：TLS 最低 1.2；地址/主题/头含 CR/LF 返回 `ErrHeaderInjection`。
- 签名算法不自实现：阿里云签名统一用 `go-alibaba/aliyun/signer`。

## 改库规则

- 公共 API 破坏性变更 → CHANGELOG + major；行为变更 → CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- README 仅四段；Quick start 与 `example_test.go` 逐字一致；导出标识符英文 godoc。
- 测试：mock/fake 不连真实服务；错误信息不得含手机号、邮箱、AK/SK、token。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go
