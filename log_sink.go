package notify

import (
	"errors"
	"strings"
)

// ErrLogSinkDisabled is returned when a log channel or log sender is constructed
// for production or staging without an explicit allow flag.
// Do not point a log sink at stdout or a log collector: it is for local development.
var ErrLogSinkDisabled = errors.New("notify: log sink is disabled in production and staging; do not attach it to stdout or a log collector")

// AllowLogSink reports whether a redacting log sink may be constructed for env.
// env "production" and "staging" (case-insensitive) are refused unless allowInProduction is true.
// Any other env, including empty, is allowed. The library does not read the process environment.
func AllowLogSink(env string, allowInProduction bool) error {
	switch strings.ToLower(strings.TrimSpace(env)) {
	case "production", "staging":
		if !allowInProduction {
			return ErrLogSinkDisabled
		}
	}
	return nil
}
