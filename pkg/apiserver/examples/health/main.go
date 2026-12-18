// Command health shows readiness checks and how they differ from liveness.
// Probes are not part of the core package: this program wires the optional
// pkg/apiserver/health middleware into apiserver.Options.
//
// /healthz only says the process is running. /readyz runs every registered
// check and returns 503 while any of them fails. The admin routes below let you
// break and restore readiness while the server keeps serving traffic.
//
//	go run ./pkg/apiserver/examples/health
//
//	curl -i localhost:8084/readyz
//	curl -i -X POST localhost:8084/admin/fail
//	curl -i localhost:8084/readyz   # 503
//	curl -i localhost:8084/healthz  # still 200
//	curl -i -X POST localhost:8084/admin/recover
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/clue-protocol/clue-core/pkg/apiserver"
	"github.com/clue-protocol/clue-core/pkg/apiserver/health"
)

var databaseUp atomic.Bool

func main() {
	databaseUp.Store(true)

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	probes, err := health.New(health.Options{
		// Each check gets its own context bounded by this timeout.
		Timeout: time.Second,
	}, logger)
	if err != nil {
		slog.Error("configure probes", "error", err)
		os.Exit(1)
	}

	srv, err := apiserver.New(&apiserver.Options{
		ReadTimeout: 5 * time.Second,
		Logger:      logger,
		Middleware:  []apiserver.Middleware{probes.Middleware()},
	})
	if err != nil {
		slog.Error("configure server", "error", err)
		os.Exit(1)
	}

	if err := probes.AddReadinessCheck("database", func(ctx context.Context) error {
		if !databaseUp.Load() {
			return errors.New("database is down")
		}
		return ctx.Err()
	}); err != nil {
		slog.Error("add database check", "error", err)
		os.Exit(1)
	}

	// A check may do its own I/O. Respect ctx so a slow dependency cannot hold
	// the probe past the health timeout.
	if err := probes.AddReadinessCheck("cache", func(ctx context.Context) error {
		select {
		case <-time.After(20 * time.Millisecond):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}); err != nil {
		slog.Error("add cache check", "error", err)
		os.Exit(1)
	}

	srv.Get("/work", func(*apiserver.Context) (apiserver.Response, *apiserver.Error) {
		b := apiserver.Bytes{ContentType: apiserver.ContentTypeJSON}
		_ = b.Encode(map[string]string{"served": "true"})
		return apiserver.Response{Bytes: b}, apiserver.ErrNone
	})
	srv.Post("/admin/fail", func(*apiserver.Context) (apiserver.Response, *apiserver.Error) {
		databaseUp.Store(false)
		return apiserver.Response{}, apiserver.ErrNone
	})
	srv.Post("/admin/recover", func(*apiserver.Context) (apiserver.Response, *apiserver.Error) {
		databaseUp.Store(true)
		return apiserver.Response{}, apiserver.ErrNone
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		slog.Error("listen", "error", err)
		os.Exit(1)
	}
	slog.Info("listening", "addr", ln.Addr().String())
	if err := srv.Serve(ctx, ln); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
