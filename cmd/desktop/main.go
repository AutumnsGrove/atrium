// Command desktop serves the desktop. "desktop serve" runs it; "desktop healthcheck" asks a running
// one whether it is up, because a distroless image has no curl.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/AutumnsGrove/desktop/internal/server"
	"github.com/AutumnsGrove/desktop/internal/version"
	"github.com/AutumnsGrove/desktop/internal/webui"
)

type settings struct {
	addr         string
	allowedHosts []string
}

func settingsFrom(getenv func(string) string) settings {
	s := settings{addr: getenv("DESKTOP_ADDR")}
	if s.addr == "" {
		s.addr = "127.0.0.1:8903"
	}
	for h := range strings.SplitSeq(getenv("DESKTOP_ALLOWED_HOSTS"), ",") {
		if h = strings.ToLower(strings.TrimSpace(h)); h != "" {
			s.allowedHosts = append(s.allowedHosts, h)
		}
	}
	return s
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], settingsFrom(os.Getenv))
	stop()
	if err != nil {
		slog.Error("desktop", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, s settings) error {
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "serve":
		return serve(ctx, s)
	case "healthcheck":
		return healthcheck(ctx, s.addr)
	default:
		return fmt.Errorf("unknown command %q: use serve or healthcheck", cmd)
	}
}

func serve(ctx context.Context, s settings) error {
	web, err := webui.FS()
	if err != nil {
		return fmt.Errorf("open embedded app: %w", err)
	}
	srv := &http.Server{
		Addr:              s.addr,
		Handler:           server.New(server.Config{AllowedHosts: s.allowedHosts, Version: version.Version, Web: web}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", s.addr, "version", version.Version)

	select {
	case err := <-failed:
		return fmt.Errorf("listen: %w", err)
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("shut down: %w", err)
	}
	return nil
}

func healthcheck(ctx context.Context, addr string) error {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("read address: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort("127.0.0.1", port)+"/healthz", nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("probe: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("probe: status %d", res.StatusCode)
	}
	return nil
}
