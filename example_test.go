package notify_test

import (
	"bytes"
	"context"
	"fmt"

	"github.com/andywang2011/go-notify"
)

func ExampleNewFailover() {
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
	// Output:
	// true
	// true
}
