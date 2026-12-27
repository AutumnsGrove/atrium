// Package server is the HTTP face of the desktop: the health check, the guards and the embedded app.
//
// There are no accounts. The tailnet is the access boundary, so the guards here only stop a browser
// being used against it: an unknown Host (DNS rebinding) and a foreign Origin (cross-site writes).
package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"
)

// Config is everything the handler needs.
type Config struct {
	// AllowedHosts are names accepted besides loopback, without ports.
	AllowedHosts []string
	Version      string
	Web          fs.FS
}

var loopbackHosts = []string{"localhost", "127.0.0.1", "::1"}

// New builds the handler.
func New(cfg Config) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", static(cfg.Web))
	mux.HandleFunc("GET /api/", http.NotFound)

	root := http.NewServeMux()
	// Outside the guards so that Meridian and the post-boot check can always reach it.
	root.HandleFunc("GET /healthz", healthz(cfg.Version))
	root.Handle("/", guard(cfg.AllowedHosts, mux))
	return root
}

func healthz(version string) http.HandlerFunc {
	// Two fields, no dependency. A map marshals with sorted keys and cannot fail.
	body, _ := json.Marshal(map[string]string{"status": "ok", "version": version})
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(body)
	}
}

func guard(allowed []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hostAllowed(r.Host, allowed) {
			http.Error(w, "unknown host", http.StatusMisdirectedRequest)
			return
		}
		if !safeMethod(r.Method) && !sameOrigin(r) {
			http.Error(w, "unknown origin", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", "frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func hostAllowed(hostport string, allowed []string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = strings.Trim(hostport, "[]")
	}
	host = strings.ToLower(host)
	return host != "" && (slices.Contains(loopbackHosts, host) || slices.Contains(allowed, host))
}

func safeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}

// sameOrigin compares host and port: another port on the same machine is another app.
func sameOrigin(r *http.Request) bool {
	u, err := url.Parse(r.Header.Get("Origin"))
	return err == nil && u.Host != "" && strings.EqualFold(u.Host, r.Host)
}

func static(web fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		immutable := strings.HasPrefix(name, "_app/immutable/")
		body, err := fs.ReadFile(web, name)
		if err != nil {
			// A missing hashed asset must not be answered with the shell.
			if immutable {
				http.NotFound(w, r)
				return
			}
			name = "index.html"
			if body, err = fs.ReadFile(web, name); err != nil {
				http.Error(w, "the web app is not built: run make web", http.StatusServiceUnavailable)
				return
			}
		}
		if immutable {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			sum := sha256.Sum256(body)
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("ETag", `"`+hex.EncodeToString(sum[:16])+`"`)
		}
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
	}
}
