// Package sms provides multi-provider SMS sending with config injection.
//
// This package is the go-notify port of github.com/andywang2011/go-sms.
//
// Design constraints:
//   - No viper, environment variables, or config file paths inside the library.
//   - No global singletons or log.Fatal; callers construct senders via New*.
//   - Twilio and Aliyun accept an optional *http.Client in Config for httptest.
//   - New* returns Sender (client_iface.go) for mocks and dependency injection.
//   - ConfigDefault: N/A — use TwilioConfig / AliyunConfig per provider.
//   - NewLogSenderForEnv builds a sink that redacts phone numbers, bodies, and template parameters.
//     Do not attach it to stdout or a log collector. NewLogSenderForEnv refuses
//     env "production" and "staging" unless allowInProduction is set.
package sms
