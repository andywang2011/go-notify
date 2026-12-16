---
name: go-notify-dev
description: >-
  Modify, extend, or fix the go-notify library (Channel with failover, sms /
  mail / push providers, redacting log sinks). Use when the user asks to change
  go-notify itself or a notification defect traces back to it. Not for writing
  demo-* business code that merely sends notifications.
---

# Working on the go-notify library

[CLAUDE.md](../../../CLAUDE.md) is the single source of truth; the
contributor rules are in [CONTRIBUTING.md](../../../CONTRIBUTING.md).

## Hard rules

- The caller injects Config. No viper, no environment reads, no Fatal, no singletons.
- Failover moves on only for `ErrNotAccepted`. Log redaction must not be relaxed.
- Alibaba Cloud signing uses `go-alibaba/aliyun/signer`; never implement it here.
- Record a behaviour change in the CHANGELOG and ask the maintainer to tag; do not touch the application side's `go.mod`.

## Procedure

1. Read `doc.go` and `go doc ./<subpackage>`.
2. Implement, with mock or fake tests, checking that no error message carries PII or a key.
3. Keep `doc.go`, `example_test.go` and `CHANGELOG.md` in step.
4. Run `go build ./... && go test -race ./...`.
