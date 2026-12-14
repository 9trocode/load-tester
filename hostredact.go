package main

import (
	"encoding/json"
	"net/url"
	"strings"
)

// publicHost is the target host as the API returns it. Credentials in the
// URL (user:pass@) are always removed: Go sends them as an Authorization
// header, so they are as secret as the stored headers. When the run asked to
// mask its host, only the scheme and host name are returned.
func publicHost(host string, mask bool) string {
	if mask {
		return maskTargetHost(host)
	}
	return stripURLUserinfo(host)
}

func stripURLUserinfo(host string) string {
	if !strings.Contains(host, "@") {
		return host
	}
	parsed, err := url.Parse(normalizeHost(host))
	if err != nil || parsed.Host == "" {
		// Unparseable: drop everything up to the last '@' before the path.
		rest := host
		scheme := ""
		if i := strings.Index(rest, "://"); i >= 0 {
			scheme, rest = rest[:i+3], rest[i+3:]
		}
		end := strings.IndexAny(rest, "/?#")
		if end < 0 {
			end = len(rest)
		}
		if at := strings.LastIndex(rest[:end], "@"); at >= 0 {
			rest = rest[at+1:]
		}
		return scheme + rest
	}
	parsed.User = nil
	return parsed.String()
}

// MarshalJSON returns the run with its host passed through publicHost.
func (t TestRun) MarshalJSON() ([]byte, error) {
	type plain TestRun
	p := plain(t)
	p.Host = publicHost(t.Host, t.MaskHost)
	return json.Marshal(p)
}
