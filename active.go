package adminlte

import (
	"net/url"
	"regexp"
	"strings"
)

const maxPatternBytes = 2048

type requestURL struct {
	host, path, query string
}

func newRequestURL(raw string) requestURL {
	u, err := url.Parse(raw)
	if err != nil {
		return requestURL{}
	}
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	return requestURL{u.Host, path, u.RawQuery}
}

func (r requestURL) matches(pattern string, b Bindings) bool {
	if len(pattern) > maxPatternBytes || pattern == "" {
		return false
	}
	if raw, ok := strings.CutPrefix(pattern, "regex:"); ok {
		path := strings.Trim(r.path, "/")
		if path == "" {
			path = "/"
		}
		return regexMatch(raw, path)
	}
	return r.matchesResolved(b.url(pattern))
}

func (r requestURL) matchesResolved(pattern string) bool {
	if len(pattern) > maxPatternBytes || pattern == "" || pattern[0] == '#' || strings.HasPrefix(pattern, "//") {
		return false
	}
	if scheme, rest, ok := strings.Cut(pattern, "://"); ok && !strings.HasPrefix(pattern, "/") {
		if !strings.EqualFold(scheme, "http") && !strings.EqualFold(scheme, "https") {
			return false
		}
		host, target := rest, "/"
		if index := strings.IndexAny(rest, "/?#"); index >= 0 {
			host, target = rest[:index], rest[index:]
			if !strings.HasPrefix(target, "/") {
				target = "/" + target
			}
		}
		if !strings.EqualFold(host, r.host) || host == "" {
			return false
		}
		pattern = target
	}
	if !strings.HasPrefix(pattern, "/") {
		return false
	}
	pattern, _, _ = strings.Cut(pattern, "#")
	target := r.path
	if strings.ContainsRune(pattern, '?') && r.query != "" {
		target += "?" + r.query
	}
	if !strings.ContainsRune(pattern, '*') {
		return target == pattern
	}
	segments := strings.Split(pattern, "*")
	for i, segment := range segments {
		segments[i] = regexp.QuoteMeta(segment)
	}
	re, err := regexp.Compile("^" + strings.Join(segments, ".*") + "$")
	return err == nil && re.MatchString(target)
}

func regexMatch(raw, path string) bool {
	if len(raw) < 2 || !strings.ContainsRune("/#~%", rune(raw[0])) {
		return false
	}
	delimiter := raw[:1]
	last := strings.LastIndex(raw[1:], delimiter) + 1
	if last == 0 {
		return false
	}
	pattern, flags := raw[1:last], raw[last+1:]
	if strings.Trim(flags, "imsu") != "" {
		return false
	}
	pattern = strings.ReplaceAll(pattern, "\\"+delimiter, delimiter)
	flags = strings.ReplaceAll(flags, "u", "")
	if flags != "" {
		pattern = "(?" + flags + ")" + pattern
	}
	re, err := regexp.Compile(pattern)
	return err == nil && re.MatchString(path)
}
