package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPublicOnlyTransportRefusesInternalAddresses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer srv.Close()
	port := srv.Listener.Addr().String()[len("127.0.0.1"):]

	client := &http.Client{Transport: publicOnlyTransport(), Timeout: 3 * time.Second}
	for _, host := range []string{
		"127.0.0.1", "127.1", "2130706433", "0x7f000001", "[::ffff:127.0.0.1]",
		"[::1]", "localhost", "169.254.169.254", "10.0.0.1", "0.0.0.0",
	} {
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://"+host+port+"/", nil)
		if resp, err := client.Do(req); err == nil {
			resp.Body.Close()
			t.Errorf("%s: request succeeded, want refusal", host)
		}
	}
}

func TestIsBlockedAddrAllowsPublic(t *testing.T) {
	if err := dialControl("tcp", "93.184.216.34:443", nil); err != nil {
		t.Fatalf("public address refused: %v", err)
	}
	if err := dialControl("tcp", "[2606:4700::1111]:443", nil); err != nil {
		t.Fatalf("public v6 address refused: %v", err)
	}
}
