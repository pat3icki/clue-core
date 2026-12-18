// Command middleware shows where middleware runs.
//
// Middleware passed to Options runs for every routed request, including 404 and
// 405 responses. Middleware added with Group.Use runs only for the routes
// registered on that group after the call, and nested groups inherit the stack
// as it exists when they are created.
//
// Health probes are ordinary middleware from pkg/apiserver/health, so they run
// inside this stack rather than bypassing it.
//
// The first middleware in a list is the outermost one.
//
//	go run ./pkg/apiserver/examples/middleware
//
//	curl -i localhost:8082/v1/whoami
//	curl -i localhost:8082/public
//	curl -i localhost:8082/missing   # still carries X-Api-Version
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
)

// userValueKey namespaces a fasthttp user value so it cannot collide with the
// router's path parameters. Middleware and endpoints share it.
const userValueKey = "example.api_version"

func main() {
	srv, err := apiserver.New(&apiserver.Options{
		ReadTimeout: 5 * time.Second,
		Middleware: []apiserver.Middleware{
			apiVersion("v1"),
		},
	})
	if err != nil {
		slog.Error("configure server", "error", err)
		os.Exit(1)
	}

	srv.Group("/v1", func(g *apiserver.Group) {
		// Applies to /v1/whoami only, because routes are composed at
		// registration time.
		g.Use(timing())

		g.Get("/whoami", func(c *apiserver.Context) (apiserver.Response, *apiserver.Error) {
			version, _ := c.UserValue(userValueKey).(string)
			b := apiserver.Bytes{ContentType: apiserver.ContentTypeJSON}
			_ = b.Encode(map[string]string{"api_version": version, "path": string(c.Path())})
			return apiserver.Response{Bytes: b}, apiserver.ErrNone
		})
	})

	// Gets the global middleware but not the group middleware.
	srv.Get("/public", func(c *apiserver.Context) (apiserver.Response, *apiserver.Error) {
		version, _ := c.UserValue(userValueKey).(string)
		b := apiserver.Bytes{ContentType: apiserver.ContentTypeJSON}
		_ = b.Encode(map[string]string{"api_version": version})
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

// apiVersion is global middleware: it runs before the router, so it also covers
// 404 and 405 responses.
func apiVersion(version string) apiserver.Middleware {
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			ctx.SetUserValue(userValueKey, version)
			ctx.Response.Header.Set("X-Api-Version", version)
			next(ctx)
		}
	}
}

// timing is group middleware. It wraps only the routes of its group, so it can
// make group-specific assumptions.
func timing() apiserver.Middleware {
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			start := time.Now()
			next(ctx)
			// Response headers may still be changed until the response is
			// written by the server.
			ctx.Response.Header.Set("X-Elapsed", time.Since(start).String())
		}
	}
}
