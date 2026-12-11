package notify_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// S-074: a log sink can only be built through the environment-gated constructor.
func TestS074_NoUngatedLogSinkConstructors(t *testing.T) {
	for file, banned := range map[string]string{
		"log_channel.go":     "NewLogChannel",
		"mail/log_mailer.go": "NewLogMailer",
		"sms/log_sender.go":  "NewLogSender",
		"push/log_sender.go": "NewLogSender",
	} {
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range parsed.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == banned {
				t.Errorf("%s still exports %s", file, banned)
			}
		}
	}
}
