// Package notify provides a unified notification Channel with failover and a
// redacting log sink, plus SMS / mail / push provider ports under subpackages.
//
// Design constraints:
//   - No viper, environment variables, or config file paths inside the library.
//   - No global singletons or log.Fatal; callers construct channels via New*.
//   - New* returns Channel (or subpackage Sender/Mailer) for mocks and DI.
//   - Failover tries the next channel only when the error is ErrNotAccepted.
//     A send that may already have been accepted is returned to the caller.
//     Providers mark ErrNotAccepted only for a definite refusal: a non-2xx
//     answer, an Aliyun business code other than OK, an SMTP failure before the
//     message body was taken, or a failed dial. A timeout or reset after the
//     request was written, and an unreadable 2xx answer, are not marked.
//   - Message.IdempotencyKey is caller-supplied and forwarded unchanged.
//   - Secrets and endpoints live on Config structs passed by the caller.
//   - Log sinks redact subject, body, html, meta, headers, and tokens. Do not
//     attach the log sinks (NewLogChannel, sms.NewLogSender, mail.NewLogMailer,
//     push.NewLogSender) to stdout or a log collector. The library has no notion
//     of deployment environments; deciding where a log sink may run is the caller's job.
//   - Heavy vendor SDKs are not required; providers use stdlib net/http or net/smtp.
package notify
