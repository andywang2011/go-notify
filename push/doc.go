// Package push provides multi-provider mobile push notification sending with config injection.
//
// This package is the go-notify port of github.com/andywang2011/go-push.
//
// Design constraints:
//   - No viper, environment variables, or config file paths inside the library.
//   - No global singletons or log.Fatal; callers construct senders via New*.
//   - FCM and APNs accept an optional HTTP client and token providers in Config for httptest.
//   - New* returns Sender (client_iface.go) for mocks and dependency injection.
//   - ConfigDefault: N/A — use FCMConfig / APNsConfig per provider.
//   - NewLogSender redacts device tokens and notification bodies. Do not attach
//     it to stdout or a log collector. NewLogSenderForEnv refuses env
//     "production" and "staging" unless allowInProduction is set.
//     APNs errors keep the host, HTTP status, and reason code. They do not
//     include the device-token path or the response body.
package push
