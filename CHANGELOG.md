# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- S-072: after the TCP dial, SMTP sets a deadline from the context (or `Config.Timeout`) and closes the connection when the context ends. A peer that accepts and never sends a 220 banner no longer blocks `Send` past the caller's deadline. The returned error wraps `ctx.Err()` when the context ended the session.

## [0.1.0] - 2026-11-30

### Added

- Root `Channel`, `Message`, `NewFailover`, redacting `NewLogChannel`, and `ValidateE164`.
- `sms` port: Twilio, Aliyun, log sender (stdlib HTTP).
- `mail` port: SMTP and log mailer.
- `push` port: FCM, APNs, log sender (stdlib HTTP).
