// Command errors shows how handler errors become HTTP responses.
//
// A returned *apiserver.Error controls status, code and client message. Any
// other error becomes a logged 500 with a generic message, so internal details
// never leak. A nil result with a nil error means 204 No Content.
//
//	go run ./pkg/apiserver/examples/errors
//
//	curl -i localhost:8083/errors/missing
//	curl -i localhost:8083/errors/internal
//	curl -i localhost:8083/empty
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/valyala/fasthttp"

	"github.com/clue-protocol/clue-core/pkg/apiserver"
)

// errUnavailable is a domain sentinel. It is mapped to an HTTP error at the
// handler boundary so the rest of the code can keep using errors.Is.
var errUnavailable = errors.New("storage unavailable")

func main() {
	srv, err := apiserver.New(&apiserver.Options{
		ReadTimeout: 5 * time.Second,
	})
	if err != nil {
		slog.Error("configure server", "error", err)
		os.Exit(1)
	}

	srv.Get("/errors/{kind}", fail)
	srv.Get("/empty", func(*apiserver.Context) (apiserver.Response, *apiserver.Error) {
		return apiserver.Response{}, apiserver.ErrNone
	})
	srv.Post("/decode", decode)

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

func fail(c *apiserver.Context) (apiserver.Response, *apiserver.Error) {
	switch c.Param("kind") {
	case "bad-request":
		return apiserver.Response{}, apiserver.ErrBadRequest("invalid_kind", "kind is not supported")
	case "missing":
		// The cause is logged, the code and message are sent.
		return apiserver.Response{}, apiserver.ErrNotFound("code_not_found", "code does not exist").
			WithCause(errors.New("row 7 absent"))
	case "teapot":
		// Any status is allowed; the constructors just cover the common ones.
		return apiserver.Response{}, &apiserver.Error{
			Status:  fasthttp.StatusTeapot,
			Code:    "teapot",
			Message: "short and stout",
		}
	case "timeout":
		// Context deadlines and net timeouts map to 504 automatically.
		return apiserver.Response{}, apiserver.ErrInternal(context.DeadlineExceeded)
	case "domain":
		return apiserver.Response{}, mapDomain(fmt.Errorf("load code: %w", errUnavailable))
	case "unknown":
		// A plain error is logged with its cause and returned as a generic 500.
		return apiserver.Response{}, apiserver.ErrInternal(errors.New("connection string leaked=secret"))
	}
	b := apiserver.Bytes{ContentType: apiserver.ContentTypeJSON}
	_ = b.Encode(map[string]string{"kind": c.Param("kind")})
	return apiserver.Response{Bytes: b}, apiserver.ErrNone
}

// mapDomain turns a domain error into a client-safe HTTP error. Keeping the
// cause attached means errors.Is still works in tests and the cause is logged.
func mapDomain(err error) *apiserver.Error {
	if errors.Is(err, errUnavailable) {
		return (&apiserver.Error{
			Status:  fasthttp.StatusServiceUnavailable,
			Code:    "unavailable",
			Message: "storage is unavailable",
		}).WithCause(err)
	}
	return apiserver.ErrInternal(err)
}

// decode returns the DecodeJSON error as-is: it is already an *apiserver.Error
// with the right status and code.
func decode(c *apiserver.Context) (apiserver.Response, *apiserver.Error) {
	var body struct {
		Name string `json:"name"`
	}
	breq, err := c.Bytes()
	if err != nil {
		return apiserver.Response{}, err
	}
	if derr := breq.Decode(&body); derr != nil {
		return apiserver.Response{}, apiserver.ErrBadRequest("invalid_json", decodeMessage(derr))
	}
	if body.Name == "" {
		return apiserver.Response{}, apiserver.ErrBadRequest("name_required", "name is required")
	}
	b := apiserver.Bytes{ContentType: apiserver.ContentTypeJSON}
	_ = b.Encode(body)
	return apiserver.Response{Bytes: b}, apiserver.ErrNone
}

func decodeMessage(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
