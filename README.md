# go-notify

Unified notification Channel (failover + redacting log) with SMS, mail, and push provider ports.
Subpackages: [sms](sms/), [mail](mail/), [push](push/).

[![Go Reference](https://pkg.go.dev/badge/github.com/andywang2011/go-notify.svg)](https://pkg.go.dev/github.com/andywang2011/go-notify)
[![test](https://github.com/andywang2011/go-notify/actions/workflows/test.yml/badge.svg)](https://github.com/andywang2011/go-notify/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Install

```bash
go get github.com/andywang2011/go-notify@latest
```

## Quick start

```go
buf := &bytes.Buffer{}
logSink := notify.NewLogChannel(buf)
ch := notify.NewFailover(
	logSink,
)
err := ch.Send(context.Background(), notify.Message{
	To:     "+15551234567",
	Body:   "hello",
	Locale: "en-US",
})
if err != nil {
	panic(err)
}
fmt.Println(buf.Len() > 0)
fmt.Println(notify.ValidateE164("+15551234567") == nil)
```

## Examples

Each directory under [`examples/`](examples) is a standalone program:

| Example | What it shows |
|---|---|
| [`failover/`](examples/failover) | when NewFailover advances to the next channel and when it must not, plus the redacting log sink |

```bash
cd examples && go run ./failover
```

`example_test.go` additionally carries the compiled examples that render on pkg.go.dev.

## License

MIT — see [LICENSE](LICENSE).
