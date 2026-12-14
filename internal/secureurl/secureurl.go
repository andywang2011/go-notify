// Package secureurl checks provider base URL overrides.
package secureurl

import (
	"errors"
	"net/netip"
	"net/url"
	"strings"
)

// Require accepts an empty value (the default endpoint is used), an https URL,
// or an http URL on a loopback host (local mocks). Everything else is refused:
// the requests carry API credentials and message content.
func Require(base string) error {
	if strings.TrimSpace(base) == "" {
		return nil
	}
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return errors.New("base url is not a valid URL")
	}
	if strings.EqualFold(u.Scheme, "https") {
		return nil
	}
	h := u.Hostname()
	if ip, perr := netip.ParseAddr(h); strings.EqualFold(u.Scheme, "http") && (strings.EqualFold(h, "localhost") || (perr == nil && ip.IsLoopback())) {
		return nil
	}
	return errors.New("base url must be https (http is allowed for loopback only)")
}
