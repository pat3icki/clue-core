// Command example is a runnable tour of pkg/apiserver.
//
// It starts an HTTP server on 127.0.0.1:8080 with a small in-memory "codes" API, a
// readiness check, group middleware, a raw fasthttp route, and graceful
// shutdown on Ctrl-C.
//
// Run it with:
//
//	go run ./pkg/apiserver/examples
//
// Then try:
//
//	curl -i localhost:8080/healthz
//	curl -i localhost:8080/readyz
//	curl -i localhost:8080/v1/codes
//	curl -i localhost:8080/v1/codes/42
//	curl -i -X POST localhost:8080/v1/codes \
//	  -H 'Content-Type: application/json' -d '{"name":"demo"}'
//	curl -i -X POST localhost:8080/v1/codes \
//	  -H 'Content-Type: application/json' -d '{"unknown":1}'
package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/valyala/fasthttp"

	"github.com/clue-protocol/clue-core/pkg/apiserver"
	"github.com/clue-protocol/clue-core/pkg/apiserver/health"
)

type createCodeRequest struct {
	Name string `json:"name"`
}

func main() {
	if err := run(); err != nil {
		slog.Error("example stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// Probes are optional: the health package supplies /healthz and /readyz as
	// middleware, so the core server stays transport-only.
	probes, err := health.New(health.Options{}, logger)
	if err != nil {
		return err
	}

	srv, err := apiserver.New(&apiserver.Options{
		ReadTimeout:     10 * time.Second,
		WriteTimeout:    10 * time.Second,
		IdleTimeout:     60 * time.Second,
		ShutdownTimeout: 5 * time.Second,
		Logger:          logger,
		Middleware:      []apiserver.Middleware{probes.Middleware()},
	})
	if err != nil {
		return err
	}

	// Readiness checks decide whether /readyz returns 200 or 503. Return an
	// error while a dependency is unavailable; the error is logged, never sent
	// to the client.
	if err := probes.AddReadinessCheck("example", func(ctx context.Context) error {
		return ctx.Err()
	}); err != nil {
		return err
	}

	// A group prefixes its routes and can stack middleware. Use applies only to
	// routes registered after the call.
	srv.Group("/v1", func(g *apiserver.Group) {
		g.Use(requestLogger(logger))

		g.Get("/codes", listCodes)
		g.Get("/codes/{code}", getCode)
		g.Post("/codes", createCode)

		// Handle registers a raw fasthttp handler for endpoints that need the
		// underlying request context. Group middleware still runs.
		g.Group("/admin", func(g *apiserver.Group) {
			g.Handle(fasthttp.MethodGet, "/stats", func(ctx *fasthttp.RequestCtx) {
				ctx.SetContentType("text/plain; charset=utf-8")
				ctx.SetBodyString("handled without the Endpoint adapter\n")
			})
		})
	})

	// Serve blocks until ctx is cancelled, then drains connections within
	// ShutdownTimeout. Signals stay in main, not in the package.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ln, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		return err
	}
	logger.Info("listening", "addr", ln.Addr().String())
	return srv.Serve(ctx, ln)
}

// listCodes returns a value, which is encoded as JSON with status 200.
func listCodes(*apiserver.Context) (apiserver.Response, *apiserver.Error) {
	b := apiserver.Bytes{ContentType: apiserver.ContentTypeJSON}
	_ = b.Encode(map[string]any{"codes": []uint32{1, 2, 3}})
	return apiserver.Response{Bytes: b}, apiserver.ErrNone
}

// getCode reads a path parameter and returns a typed error for a missing code.
// The *apiserver.Error status, code and message are sent to the client.
func getCode(c *apiserver.Context) (apiserver.Response, *apiserver.Error) {
	code := c.Param("code")
	if code != "42" {
		return apiserver.Response{}, apiserver.ErrNotFound("code_not_found", "code does not exist")
	}
	b := apiserver.Bytes{ContentType: apiserver.ContentTypeJSON}
	_ = b.Encode(map[string]string{"code": code, "name": "demo"})
	return apiserver.Response{Bytes: b}, apiserver.ErrNone
}

// createCode decodes a JSON body strictly: unknown fields, trailing data and a
// non-JSON content type are rejected before the handler sees the value.
func createCode(c *apiserver.Context) (apiserver.Response, *apiserver.Error) {
	var req createCodeRequest
	breq, err := c.Bytes()
	if err != nil {
		return apiserver.Response{}, err
	}
	if derr := breq.Decode(&req); derr != nil {
		return apiserver.Response{}, apiserver.ErrBadRequest("invalid_json", derr.Error())
	}
	if req.Name == "" {
		return apiserver.Response{}, apiserver.ErrBadRequest("name_required", "name is required")
	}
	b := apiserver.Bytes{ContentType: apiserver.ContentTypeJSON}
	_ = b.Encode(map[string]string{"id": "42", "name": req.Name})
	return apiserver.Response{Bytes: b}, apiserver.ErrNone
}

// requestLogger is ordinary fasthttp middleware. Middleware passed to
// apiserver.Options runs for every routed request; this one runs only inside
// the /v1 group.
func requestLogger(logger *slog.Logger) apiserver.Middleware {
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			start := time.Now()
			next(ctx)
			logger.Info("request",
				"method", string(ctx.Method()),
				"path", string(ctx.Path()),
				"status", ctx.Response.StatusCode(),
				"duration", time.Since(start),
				"request_id", string(ctx.Response.Header.Peek("X-Request-ID")),
			)
		}
	}
}
