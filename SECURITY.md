# Security Policy

## Supported Versions

Only the latest minor release receives security fixes.

## Log sinks

`NewLogChannelForEnv`, `sms.NewLogSenderForEnv`, `mail.NewLogMailerForEnv`, and `push.NewLogSenderForEnv` build local-development sinks. They redact message content, but they are not a place to collect production logs.

In production and staging, call the `New*ForEnv` constructors. Those constructors return an error unless `allowInProduction` is explicitly set. Even then, do not point the writer at stdout or a log collector.

## Reporting a Vulnerability

Open a private security advisory on GitHub, or contact the repository maintainers.
Do not file public issues for undisclosed vulnerabilities.
