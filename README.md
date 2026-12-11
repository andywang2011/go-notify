# go-notify

Unified notification Channel (failover + redacting log) with SMS, mail, and push provider ports.

Subpackages: [sms](sms/), [mail](mail/), [push](push/).

## Install

```bash
go get github.com/andywang2011/go-notify@v0.1.0
```

## Quick start

```go
buf := &bytes.Buffer{}
logSink, err := notify.NewLogChannelForEnv(buf, "development", false)
if err != nil {
	panic(err)
}
ch := notify.NewFailover(
	logSink,
)
err = ch.Send(context.Background(), notify.Message{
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

```bash
go test -run Example ./...
```

Provider ports:

```bash
go test ./sms/... ./mail/... ./push/...
```

## License

MIT — see [LICENSE](LICENSE).
