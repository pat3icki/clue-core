// Command form shows how to read form data from a request using Context.Bytes.
//
// Context.Bytes automatically assigns Bytes.ContentType when the client sends a
// Content-Type header. For application/x-www-form-urlencoded, parse the raw
// body (Bytes.Encode/Decode support JSON and application/go-glob only).
//
//	go run ./pkg/apiserver/examples/form
//
//	curl -i -X POST localhost:8085/form \
//	  -H 'Content-Type: application/x-www-form-urlencoded' \
//	  -d 'name=alice&color=blue'
package main

import (
	"context"
	"log/slog"
	"net"
	"net/url"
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

	srv.Post("/form", func(c *apiserver.Context) (apiserver.Response, *apiserver.Error) {
		// ContentType is auto-assigned from the request Content-Type header when sent.
		b, apiErr := c.Bytes()
		if apiErr != nil {
			return apiserver.Response{}, apiErr
		}

		if b.ContentType != apiserver.ContentTypeFormURLEncoded {
			return apiserver.Response{}, apiserver.ErrUnsupportedMediaType(
				"unsupported_media_type",
				"expected application/x-www-form-urlencoded",
			)
		}

		var values url.Values
		if err := b.Decode(&values); err != nil {
			return apiserver.Response{}, apiserver.ErrBadRequest("invalid_form", "form body could not be decoded: "+err.Error())
		}

		name := values.Get("name")
		if name == "" {
			return apiserver.Response{}, apiserver.ErrBadRequest("name_required", "name is required")
		}

		// Content types can also be parsed from strings.
		respType := apiserver.ParseContentType("application/json; charset=utf-8")
		resp := apiserver.Bytes{ContentType: respType}
		if err := resp.Encode(map[string]string{
			"name":         name,
			"color":        values.Get("color"),
			"content_type": string(b.ContentType),
		}); err != nil {
			return apiserver.Response{}, apiserver.ErrInternal(err)
		}
		return apiserver.Response{Bytes: resp}, apiserver.ErrNone
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ln, err := net.Listen("tcp", "127.0.0.1:8085")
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
