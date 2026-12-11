// Package mail provides a small, testable SMTP mail helper with config injection.
//
// This package is the go-notify port of github.com/andywang2011/go-mail.
//
// Design constraints (for use in application frameworks):
//   - No viper, no global singletons, no log.Fatal inside the library.
//   - Constructors return Mailer (client_iface.go) for mocks and dependency injection.
//   - Use ConfigDefault() for SMTP tuning defaults; credentials still come from the caller.
//   - Send accepts context.Context for dial and IO deadlines.
//   - When Username is set, the server must advertise AUTH. Otherwise Send
//     returns ErrAUTHRequired and does not submit the message.
//
// Use NewSMTP for production delivery and NewLogMailerForEnv for local development.
// The log mailer redacts subject, bodies, and headers. Do not attach it to stdout
// or a log collector. NewLogMailerForEnv refuses env "production" and "staging"
// unless allowInProduction is set.
package mail
