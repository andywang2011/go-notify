# Security Policy

## Supported Versions

Only the latest minor release receives security fixes.

## Log sinks

`NewLogChannel`, `sms.NewLogSender`, `mail.NewLogMailer`, and `push.NewLogSender` build local-development sinks. They redact message content, but they are not a place to collect production logs.

The library does not know about deployment environments. Decide in your application where a log sink may run, and never point its writer at stdout or a log collector in production.

## Reporting a Vulnerability

Open a private security advisory on GitHub, or contact the repository maintainers.
Do not file public issues for undisclosed vulnerabilities.
