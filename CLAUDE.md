# go-notify AI development context

> Single source of truth. `AGENTS.md` is a symlink to this file.
> These files live in the upstream monorepo and are not published with this
> repository: the repository-wide rules (monorepo root `AGENTS.md`), the library
> authoring and release standard (`docs/GO_LIBS.md`), and the module index
> (`GO_MODULES.md`).

## Scope

- Standalone module `github.com/andywang2011/go-notify`: a unified notification `Channel` with failover and a redacting log sink, plus the `sms`, `mail` and `push` subpackages holding each channel's providers.
- The only go-* dependency is `go-alibaba/aliyun/signer` for Alibaba Cloud RPC signing, a zero-dependency nested module. No vendor SDK is ever pulled in; outbound traffic uses the standard library's `net/http` and `net/smtp`.

## Commands

```bash
go build ./... && go test -race ./...
go doc ./sms
```

## Design constraints (doc.go is the source of truth)

- The caller injects Config. No viper, no environment reads, no `log.Fatal`, no package-level singletons. `New*` returns an interface.
- Failover moves to the next channel only on `ErrNotAccepted`; a send error that may already have been accepted is returned as is.
- The log sink redacts the subject, body, meta, headers and tokens. The library **never mentions an environment name** such as production or staging: `NewLogChannel`, `NewLogSender` and `NewLogMailer` take no environment parameter, and whether to allow something is the caller's decision, because the notion of an environment belongs to the application framework rather than an open-source library.
- SMTP requires TLS 1.2 or better. An address, subject or header containing CR or LF returns `ErrHeaderInjection`.
- Never implement a signing algorithm here: Alibaba Cloud signing always goes through `go-alibaba/aliyun/signer`.

## Rules for changing this library

- A breaking change to the public API takes CHANGELOG plus a major version. A behaviour change goes in the CHANGELOG, then ask the maintainer to tag. Do not touch the application side's `go.mod` and do not add a `replace`.
- The README has exactly four sections; the Quick start stays word for word identical to `example_test.go`. Every exported identifier carries English godoc.
- Tests: mocks and fakes only, never a real service. An error message must never contain a phone number, an email address, an access key or a token.

## Document index

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go
