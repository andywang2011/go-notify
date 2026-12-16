// Command failover shows how notify.NewFailover decides whether to try the next
// channel, which is the one behaviour in this library that is easy to get
// wrong: it advances only on ErrNotAccepted, because any other error may mean
// the message was already delivered.
//
//	go run ./failover
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	notify "github.com/andywang2011/go-notify"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()
	msg := notify.Message{
		To:             "+14155550123",
		Subject:        "Verification code",
		Body:           "Your code is 123456",
		IdempotencyKey: "signup-42",
	}

	// Case 1 — the primary rejects the message outright, so failover is safe:
	// nothing was delivered, and the backup takes over.
	fmt.Println("1. primary returns ErrNotAccepted -> backup is tried")
	ch := notify.NewFailover(
		&stub{name: "primary", err: notify.ErrNotAccepted},
		&stub{name: "backup"},
	)
	if err := ch.Send(ctx, msg); err != nil {
		return err
	}

	// Case 2 — the primary fails with a transport error. The provider may well
	// have accepted the message before the connection dropped, so retrying on
	// another channel risks sending the same code twice. Failover stops.
	fmt.Println("\n2. primary returns a transport error -> failover stops, no double send")
	ch = notify.NewFailover(
		&stub{name: "primary", err: errors.New("connection reset")},
		&stub{name: "backup"},
	)
	err := ch.Send(ctx, msg)
	if err == nil {
		return fmt.Errorf("a transport error was swallowed; that is a bug")
	}
	fmt.Printf("   Send returned: %v\n", err)

	// Case 3 — every channel declines. The caller gets an error and decides
	// whether to queue the message for later.
	fmt.Println("\n3. every channel declines -> the caller is told")
	ch = notify.NewFailover(
		&stub{name: "primary", err: notify.ErrNotAccepted},
		&stub{name: "backup", err: notify.ErrNotAccepted},
	)
	err = ch.Send(ctx, msg)
	if err == nil {
		return fmt.Errorf("an all-channels-declined send reported success; that is a bug")
	}
	fmt.Printf("   Send returned: %v\n", err)

	// The log channel redacts recipient and body, so a notification can be
	// traced without writing a phone number or a one-time code to disk.
	fmt.Println("\n4. the log channel redacts the recipient and the body:")
	fmt.Print("   ")
	if err := notify.NewLogChannel(os.Stdout).Send(ctx, msg); err != nil {
		return err
	}

	return nil
}

// stub stands in for an SMS, mail or push provider. Real ones are built from
// the sms, mail and push subpackages.
type stub struct {
	name string
	err  error
}

func (s *stub) Send(_ context.Context, msg notify.Message) error {
	if s.err != nil {
		fmt.Printf("   %-8s declined: %v\n", s.name, s.err)
		return s.err
	}
	fmt.Printf("   %-8s accepted (idempotency key %q)\n", s.name, msg.IdempotencyKey)
	return nil
}
