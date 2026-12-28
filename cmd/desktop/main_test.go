package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestSettings(t *testing.T) {
	// Loopback by default: tailscale serve is the only way in (house sheet 2.5).
	s := settingsFrom(env(nil))
	if s.addr != "127.0.0.1:8903" || len(s.allowedHosts) != 0 {
		t.Fatalf("defaults %+v", s)
	}
	s = settingsFrom(env(map[string]string{"DESKTOP_ADDR": ":8080", "DESKTOP_ALLOWED_HOSTS": " Box.ts.net , ,other "}))
	if s.addr != ":8080" || len(s.allowedHosts) != 2 || s.allowedHosts[0] != "box.ts.net" || s.allowedHosts[1] != "other" {
		t.Fatalf("got %+v", s)
	}
}

func TestHealthcheck(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		ok     bool
	}{{"happy", http.StatusOK, true}, {"bad", http.StatusInternalServerError, false}} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(tc.status) }))
			defer srv.Close()
			_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			if err := healthcheck(t.Context(), ":"+port); (err == nil) != tc.ok {
				t.Fatalf("got %v", err)
			}
		})
	}
}
