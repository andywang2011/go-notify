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
//   - NewLogSender builds a sink that redacts device tokens and notification bodies. Do not attach
//     it to stdout or a log collector.
//     APNs errors keep the host, HTTP status, and reason code. They do not
//     include the device-token path or the response body.
//   - FCM and APNs copy Message.IdempotencyKey (max 64 bytes) to the provider
//     collapse fields. If one token is accepted and a later token fails, Send
//     returns *PartialError listing the accepted tokens and does not wrap
//     notify.ErrNotAccepted. A failure before any accept wraps it only when
//     the provider refused (non-2xx or a failed dial); a timeout does not.
//   - A token the provider reports as dead (FCM UNREGISTERED; APNs Unregistered,
//     BadDeviceToken, DeviceTokenNotForTopic) matches ErrInvalidToken and is
//     listed in *InvalidTokenError or PartialError.Invalid so the caller can
//     drop it. It is skipped, the rest of the batch is still sent.
package push
