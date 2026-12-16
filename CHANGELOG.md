# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.4.1] - 2026-12-16

### Documentation

- Added a runnable `Example*` for `mail`: a subject or recipient carrying CR or LF is refused with `ErrHeaderInjection` rather than sanitised, so user-supplied data cannot append an SMTP header such as a `Bcc`.
- Added `examples/failover`, a standalone program covering a scenario the README cannot show in one snippet. It is a separate module with a `replace` onto this checkout, and CI builds and vets it, so it cannot go stale.
- `README.md` carries the standard badge row (pkg.go.dev, the `test` workflow, the licence), so the published repository states its build and licence status up front.
- The `Examples` section now states where runnable examples are, rather than asking the reader to go looking in the test files.
- The AI agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) are now in English, so a consumer's coding agent can read the architecture rules it is expected to follow. `scripts/check_no_han.py` no longer exempts them, and now also covers `.mdc` and `.sql`, so this cannot regress.
- Agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) no longer link to monorepo files that are not published with this repository; those references are now plain text. The `.cursor/rules` glob matches this repository's own files instead of a path that only exists in the monorepo.
- Added the missing English godoc on `push.InvalidTokenError.Error`, `push.PartialError.Error` and `push.PartialError.Unwrap`, so every exported identifier in this module is documented on pkg.go.dev.

## [0.4.0] - 2026-12-14

### Changed (breaking)

- The library no longer knows deployment environment names. `NewLogChannelForEnv`, `sms.NewLogSenderForEnv`, `mail.NewLogMailerForEnv`, `push.NewLogSenderForEnv`, `AllowLogSink` and `ErrLogSinkDisabled` are removed (they hard-coded `"production"` / `"staging"`, a convention of one application framework). Use `NewLogChannel(w)`, `sms.NewLogSender(w)`, `mail.NewLogMailer(w)`, `push.NewLogSender(w)`; whether a log sink may run in a deployment is the caller's decision. Redaction is unchanged. **Needs a minor bump with a note; callers must rename.**

### Changed

- **Failover now works for sms and mail.** Only `push` ever returned `ErrNotAccepted`, so `NewFailover(aliyun, twilio)` never switched channel. Now a definite refusal is `ErrNotAccepted` in every provider: a non-2xx answer (Twilio, Aliyun, FCM, APNs), an Aliyun `Code` other than `OK`, an SMTP failure before the message body was taken (dial, TLS, STARTTLS/AUTH, `MAIL FROM`, `RCPT TO`, `DATA`, or a reply code to the final `.`), and a failed dial. A timeout or reset after the request was written, and an unreadable 2xx answer, stay unmarked: the message may have been accepted. **Behaviour change.**
- `push`: a first-token failure was always `ErrNotAccepted`, including timeouts, which could send a duplicate through the next channel. Only a definite refusal is marked now. **Behaviour change.**
- `push`: a token the provider reports dead no longer stops the batch; it is skipped and the other tokens are still sent. **Behaviour change.**
- `mail`: a failing `QUIT` after the server took the message is ignored; it used to make `Send` return an error and invite a resend.

### Added

- `push.ErrInvalidToken`, `push.InvalidTokenError` and `PartialError.Invalid`: dead FCM / APNs tokens (`UNREGISTERED`, `Unregistered`, `BadDeviceToken`, `DeviceTokenNotForTopic`) can be detected with `errors.Is` / `errors.As` and dropped. Error text still never contains token values.

### Fixed

- `sms`: a Twilio `From` that is a Messaging Service SID (`MG` + 32 hex) is sent as `MessagingServiceSid`; it was sent as `From` and refused.
- `sms`: the Aliyun `SignatureNonce` is random (was `UnixNano`, which can repeat under concurrency and be refused as a replay).

### Security

- `BaseURL` overrides (Twilio, FCM, APNs) must be https, or http on a loopback host.
- SMTP: From and To must parse as email addresses, and the envelope (`MAIL FROM` / `RCPT TO`) uses the bare address, so `Name <a@b>` works and a crafted value cannot reach the SMTP dialogue. Headers `From`, `To`, `Subject`, `Date`, `MIME-Version`, `Content-Type`, `Content-Transfer-Encoding` cannot be overridden through `Message.Headers`; NUL is rejected like CR/LF.
- APNs: custom `Data` can no longer replace the `aps` payload; device token and FCM project id are path-escaped.
- `Config.String/GoString/LogValue` for `mail.Config`, `sms.TwilioConfig` and `sms.AliyunConfig`: no secret in `%+v`, `%#v` or slog JSON.

### Fixed

- `push` no longer rewrites the caller's `Message.Tokens` slice (trimming now happens on send).

## [0.3.2] - 2026-12-13

### Added

- Fuzz test for `ValidateE164` (`FuzzValidateE164`).

## [0.3.1] - 2026-12-12

## [0.3.0] - 2026-12-12

### Changed

- Aliyun SMS signing now uses `github.com/andywang2011/go-aliyun/signer` (`SignRPC`) instead of a private copy. This adds go-notify's first go-* dependency (the signer module has no dependencies of its own); run `go get github.com/andywang2011/go-aliyun/signer@<tag>` once the signer tag exists. An empty AccessKey secret is now rejected before the request is sent.
- `go` directive raised to 1.27.5; `s074_constructors_test.go` renamed `constructors_test.go`.

### Security

- SMTP implicit-TLS and STARTTLS connections set `MinVersion: TLS 1.2` explicitly.

### Added

- CI workflow (vet, race tests, staticcheck, blocking govulncheck, README check), lint and secret-scan config, and AI agent scaffolding (CLAUDE.md, AGENTS.md, .claude skill, .cursor rule).

## [0.2.0] - 2026-12-11

### Added

- `mail.AsChannel`, `sms.AsChannel`, `push.AsChannel` adapt each sender to `notify.Channel`. Failover moves on only for errors wrapping `notify.ErrNotAccepted`.

### Changed

- **Breaking:** `push.APNsConfig` no longer has `KeyID` and `TeamID`; they were required but never used (P2 B99).

### Security

- SMS senders require E.164 digits before calling the provider; `ValidateE164` accepts ASCII digits only (SEC-007).
- Minimum Go version is now 1.27.4 (GO-2026-6859, `net/http` `MaxBytesReader` crash).

### Breaking

- S-113: `sms.Message` and `mail.Message` gain `IdempotencyKey`: Aliyun SMS sends it as `OutId`, SMTP uses it for `Message-ID`. Twilio has no equivalent field and ignores it.
- S-074: `NewLogChannel`, `sms.NewLogSender`, `mail.NewLogMailer` and `push.NewLogSender` are removed. Use the `New*ForEnv` constructors, which refuse `production` and `staging` unless allowed.
- S-113: `Failover` tries the next channel only when the error wraps `ErrNotAccepted`. Any other error, including "the provider accepted the message and then the call timed out", is returned to the caller. Callers that previously relied on every error failing over must return `ErrNotAccepted` only when nothing was accepted.
- S-113: `notify.Message` and `push.Message` gain `IdempotencyKey`. FCM writes it to `android.collapse_key` and `apns.headers.apns-collapse-id`. APNs writes it to the `apns-collapse-id` header. Keys longer than 64 bytes are rejected and no request is sent.
- S-113: FCM and APNs `Send` return `*push.PartialError` (with `Accepted` token list) when an earlier token succeeded and a later one failed. That error does not wrap `ErrNotAccepted`. A failure before any token is accepted does. FCM API errors keep the HTTP status and the Google `error.status` code and drop the response body.

### Fixed

- S-072: after the TCP dial, SMTP sets a deadline from the context (or `Config.Timeout`) and closes the connection when the context ends. A peer that accepts and never sends a 220 banner no longer blocks `Send` past the caller's deadline. The returned error wraps `ctx.Err()` when the context ended the session.
- S-073: Aliyun SMS sends RPC parameters in a POST body instead of the query string. `AliyunConfig.Endpoint` must be `https` (the default already is). Transport errors keep the host and the underlying error, and drop `url.Error.URL`. API failures keep the host, HTTP status, and Aliyun `Code`; the response body and `Message` text are not included.
- S-074: log sinks (`NewLogChannel`, `sms.NewLogSender`, `mail.NewLogMailer`, `push.NewLogSender`) share one redaction pass. Subject, body, HTML, meta, headers, tokens, and template parameters are masked; phone numbers and email addresses on to/from keep only a short hint. `New*ForEnv` returns `ErrLogSinkDisabled` for env `production` and `staging` unless `allowInProduction` is true. Do not attach these writers to stdout or a log collector (see SECURITY.md). APNs transport errors drop the request URL (it contains the device token). APNs and Twilio API errors keep the HTTP status and the vendor code (`reason` / numeric `code`) and drop the response body.
- S-076: when `Username` is set and the server does not advertise SMTP `AUTH`, `Send` returns `ErrAUTHRequired` and does not issue `MAIL`. An empty username still allows a server without `AUTH`.

## [0.1.0] - 2026-11-30

### Added

- Root `Channel`, `Message`, `NewFailover`, redacting `NewLogChannel`, and `ValidateE164`.
- `sms` port: Twilio, Aliyun, log sender (stdlib HTTP).
- `mail` port: SMTP and log mailer.
- `push` port: FCM, APNs, log sender (stdlib HTTP).
