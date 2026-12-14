package main

import (
	"encoding/json"
	"net/netip"
	"strings"
	"testing"
)

func TestTestRunJSONHidesSecrets(t *testing.T) {
	run := TestRun{
		Host:    "https://alice:s3cret@api.example.com/v1?key=abc",
		Body:    `{"password":"hunter2"}`,
		Headers: map[string]string{"Authorization": "Bearer tok"},
	}
	out, err := json.Marshal(run)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"s3cret", "alice", "hunter2", "Bearer tok"} {
		if strings.Contains(string(out), secret) {
			t.Errorf("JSON contains %q: %s", secret, out)
		}
	}
	if !strings.Contains(string(out), `"host":"https://api.example.com/v1?key=abc"`) {
		t.Errorf("unmasked host should keep path and query: %s", out)
	}

	run.MaskHost = true
	out, _ = json.Marshal(run)
	if strings.Contains(string(out), "key=abc") || !strings.Contains(string(out), `"host":"https://api.example.com/…"`) {
		t.Errorf("masked host: %s", out)
	}

	// Pointers and slices use the same marshaller.
	out, _ = json.Marshal([]*TestRun{{Host: "http://u:p@h.example/"}})
	if strings.Contains(string(out), "u:p@") {
		t.Errorf("slice of runs leaks userinfo: %s", out)
	}
}

func TestStripURLUserinfo(t *testing.T) {
	for in, want := range map[string]string{
		"https://api.example.com/x":       "https://api.example.com/x",
		"https://u:p@api.example.com/x":   "https://api.example.com/x",
		"u:p@api.example.com:8080/x":      "http://api.example.com:8080/x",
		"https://api.example.com/a@b":     "https://api.example.com/a@b",
		"https://a@b@api.example.com/%zz": "https://api.example.com/%zz",
	} {
		if got := stripURLUserinfo(in); got != want {
			t.Errorf("stripURLUserinfo(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsBlockedAddrTransitionRanges(t *testing.T) {
	for _, s := range []string{
		"64:ff9b::a9fe:a9fe",   // NAT64 of 169.254.169.254
		"64:ff9b:1::a9fe:a9fe", // local-use NAT64
		"168.63.129.16",        // Azure WireServer
		"::ffff:168.63.129.16",
		"2002:a9fe:a9fe::",   // 6to4
		"2001:0:a9fe:a9fe::", // Teredo
		"::ffff:169.254.169.254",
		"::ffff:10.0.0.1",
	} {
		if !isBlockedAddr(netip.MustParseAddr(s)) {
			t.Errorf("%s allowed, want blocked", s)
		}
	}
}

func TestDialControlRefusesLiteralAddresses(t *testing.T) {
	for _, a := range []string{"127.0.0.1:80", "[::1]:80", "169.254.169.254:80", "10.1.2.3:443", "[64:ff9b:1::a9fe:a9fe]:80"} {
		err := dialControl("tcp", a, nil)
		if err == nil || !strings.Contains(err.Error(), "refusing to dial") {
			t.Errorf("%s: err = %v, want refusal", a, err)
		}
	}
}
