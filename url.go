package adminlte

import (
	"errors"
	"net/url"
	"strings"
	"unicode"
)

// SafeURL is a validated replacement for the PHP menu URL helper's output.
// Obtain it with ParseURL, for example ParseURL("/reports?period=weekly").
type SafeURL struct{ raw string }

// ErrURL identifies URLs outside the supported forms.
var ErrURL = errors.New("adminlte: expected an HTTP(S) URL, a rooted path, or a fragment")

// ParseURL accepts HTTP(S), single-slash rooted paths and fragments.
// For example, ParseURL("#navigation") succeeds. Escape the result as HTML separately.
func ParseURL(raw string) (SafeURL, error) {
	if raw == "" || strings.IndexFunc(raw, func(r rune) bool {
		return r == '\\' || unicode.IsSpace(r) || unicode.IsControl(r)
	}) >= 0 {
		return SafeURL{}, ErrURL
	}
	if strings.HasPrefix(raw, "#") || (strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//")) {
		return SafeURL{raw}, nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil ||
		(u.Scheme != "https" && u.Scheme != "http") {
		return SafeURL{}, ErrURL
	}
	return SafeURL{raw}, nil
}

// String returns the validated URL before HTML escaping, or "" for the zero value.
func (u SafeURL) String() string { return u.raw }

func rootedAction(raw string) bool {
	_, err := ParseURL(raw)
	return err == nil && strings.HasPrefix(raw, "/") && !strings.Contains(raw, "#")
}

func assetURL(raw string) SafeURL {
	if strings.HasPrefix(raw, "//") {
		raw = "https:" + raw
	}
	if !strings.HasPrefix(raw, "/") && !strings.HasPrefix(strings.ToLower(raw), "https://") {
		return SafeURL{}
	}
	safe, _ := ParseURL(raw)
	return safe
}
