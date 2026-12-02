# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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
