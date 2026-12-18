// Command serve uses Serve with a listener the caller owns instead of Run with
// Options.Addr. This is the escape hatch for embedding apiserver in a process
// that already has a listener, or for wrapping it in TLS.
//
// //	go run ./pkg/apiserver/examples/serve
//
// The program prints the actual address, which is random in this example, then
// serves one route:
//
//	curl -i http://127.0.0.1:<port>/where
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

	srv.Get("/where", func(*apiserver.Context) (apiserver.Response, *apiserver.Error) {
		b := apiserver.Bytes{ContentType: apiserver.ContentTypeJSON}
		_ = b.Encode(map[string]string{"listener": "caller-owned"})
		return apiserver.Response{Bytes: b}, apiserver.ErrNone
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		slog.Error("listen", "error", err)
		os.Exit(1)
	}
	slog.Info("serving", "addr", ln.Addr().String())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Serve closes ln on return. For TLS, pass a tls.Listener here.
	if err := srv.Serve(ctx, ln); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
