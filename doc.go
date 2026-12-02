// Package notify provides a unified notification Channel with failover and a
// redacting log sink, plus SMS / mail / push provider ports under subpackages.
//
// Design constraints:
//   - No viper, environment variables, or config file paths inside the library.
//   - No global singletons or log.Fatal; callers construct channels via New*.
//   - New* returns Channel (or subpackage Sender/Mailer) for mocks and DI.
//   - Failover tries the next channel only when the error is ErrNotAccepted.
//     A send that may already have been accepted is returned to the caller.
//   - Message.IdempotencyKey is caller-supplied and forwarded unchanged.
//   - Secrets and endpoints live on Config structs passed by the caller.
//   - Log sinks redact subject, body, html, meta, headers, and tokens. Do not
//     attach NewLogChannel or the sms/mail/push log senders to stdout or a log
//     collector. New*ForEnv refuses env "production" and "staging" unless
//     allowInProduction is set.
//   - Heavy vendor SDKs are not required; providers use stdlib net/http or net/smtp.
//   - go-sms / go-mail / go-push remain available during migration.
package notify
