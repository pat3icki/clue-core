// Command basic is the smallest useful apiserver program: one route, defaults
// for everything except the listen address and read timeout, graceful shutdown.
//
//	go run ./pkg/apiserver/examples/basic
//
//	curl -i localhost:8081/ping
package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/clue-protocol/clue-core/pkg/apiserver"
)

func main() {
	srv, err := apiserver.New(&apiserver.Options{
		ReadTimeout: 5 * time.Second,
	})
	if err != nil {
		slog.Error("configure server", "error", err)
		os.Exit(1)
	}

	// A non-nil result is encoded as JSON with status 200.
	srv.Get("/ping", func(*apiserver.Context) (apiserver.Response, *apiserver.Error) {
		b := apiserver.Bytes{ContentType: apiserver.ContentTypeJSON}
		_ = b.Encode(map[string]string{"pong": "true"})
		return apiserver.Response{Bytes: b}, apiserver.ErrNone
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
