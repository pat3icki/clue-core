package example_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/valyala/fasthttp"

	"github.com/clue-protocol/clue-core/pkg/apiserver"
	"github.com/clue-protocol/clue-core/pkg/apiserver/health"
)

func newServer(t *testing.T) *apiserver.Server {
	t.Helper()

	srv, err := apiserver.New(&apiserver.Options{
		ReadTimeout: time.Second,
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return srv
}

// do runs a request through the fully wrapped handler. No listener and no
// network: Handler is the same function fasthttp would call.
func do(srv *apiserver.Server, method, path, body string) *fasthttp.RequestCtx {
	var req fasthttp.Request
	req.Header.SetMethod(method)
	req.SetRequestURI(path)
	if body != "" {
		req.SetBodyString(body)
		req.Header.SetContentType("application/json")
	}

	var ctx fasthttp.RequestCtx
	ctx.Init(&req, &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 40000}, nil)
	srv.Handler()(&ctx)
	return &ctx
}

type errorEnvelope struct {
	Error struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestID string `json:"request_id"`
	} `json:"error"`
}

func decodeJSON[T any](t *testing.T, ctx *fasthttp.RequestCtx) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(ctx.Response.Body(), &value); err != nil {
		t.Fatalf("decode %q: %v", ctx.Response.Body(), err)
	}
	return value
}

func TestCreateAndRead(t *testing.T) {
	srv := newServer(t)
	srv.Group("/v1", func(g *apiserver.Group) {
		g.Post("/codes", func(c *apiserver.Context) (apiserver.Response, *apiserver.Error) {
			var req struct {
				Name string `json:"name"`
			}
			breq, err := c.Bytes()
			if err != nil {
				return apiserver.Response{}, err
			}
			if derr := breq.Decode(&req); derr != nil {
				return apiserver.Response{}, apiserver.ErrBadRequest("invalid_json", derr.Error())
			}
			b := apiserver.Bytes{ContentType: apiserver.ContentTypeJSON}
			_ = b.Encode(map[string]string{"name": req.Name})
			return apiserver.Response{Bytes: b}, apiserver.ErrNone
		})
		g.Get("/codes/{code}", func(c *apiserver.Context) (apiserver.Response, *apiserver.Error) {
			b := apiserver.Bytes{ContentType: apiserver.ContentTypeJSON}
			_ = b.Encode(map[string]string{"code": c.Param("code")})
			return apiserver.Response{Bytes: b}, apiserver.ErrNone
		})
	})

	ctx := do(srv, fasthttp.MethodPost, "/v1/codes", `{"name":"demo"}`)
	if got, want := ctx.Response.StatusCode(), fasthttp.StatusOK; got != want {
		t.Fatalf("status = %d, want %d", got, want)
	}
	created := decodeJSON[map[string]string](t, ctx)
	if created["name"] != "demo" {
		t.Fatalf("created = %+v", created)
	}
	if id := string(ctx.Response.Header.Peek("X-Request-ID")); len(id) < 8 {
		t.Fatalf("request id = %q", id)
	}

	ctx = do(srv, fasthttp.MethodGet, "/v1/codes/42", "")
	if got, want := ctx.Response.StatusCode(), fasthttp.StatusOK; got != want {
		t.Fatalf("status = %d, want %d", got, want)
	}
	read := decodeJSON[map[string]string](t, ctx)
	if read["code"] != "42" {
		t.Fatalf("read = %+v", read)
	}
}

func TestErrors(t *testing.T) {
	srv := newServer(t)
	srv.Post("/codes", func(c *apiserver.Context) (apiserver.Response, *apiserver.Error) {
		var body struct {
			Name string `json:"name"`
		}
		breq, err := c.Bytes()
		if err != nil {
			return apiserver.Response{}, err
		}
		if derr := breq.Decode(&body); derr != nil {
			return apiserver.Response{}, apiserver.ErrBadRequest("invalid_json", derr.Error())
		}
		b := apiserver.Bytes{ContentType: apiserver.ContentTypeJSON}
		_ = b.Encode(body)
		return apiserver.Response{Bytes: b}, apiserver.ErrNone
	})
	srv.Get("/typed", func(*apiserver.Context) (apiserver.Response, *apiserver.Error) {
		return apiserver.Response{}, apiserver.ErrNotFound("code_not_found", "code does not exist")
	})
	srv.Get("/empty", func(*apiserver.Context) (apiserver.Response, *apiserver.Error) {
		return apiserver.Response{}, apiserver.ErrNone
	})

	cases := []struct {
		name   string
		method string
		path   string
		body   string
		status int
		code   string
	}{
		{"typed error", fasthttp.MethodGet, "/typed", "", fasthttp.StatusNotFound, "code_not_found"},
		{"unknown route", fasthttp.MethodGet, "/missing", "", fasthttp.StatusNotFound, "not_found"},
		{"wrong method", fasthttp.MethodGet, "/codes", "", fasthttp.StatusMethodNotAllowed, "method_not_allowed"},
		{"unknown field", fasthttp.MethodPost, "/codes", `{"name":"top-secret-value","extra":1}`, fasthttp.StatusBadRequest, "invalid_json"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := do(srv, tc.method, tc.path, tc.body)
			if got := ctx.Response.StatusCode(); got != tc.status {
				t.Fatalf("status = %d, want %d", got, tc.status)
			}
			envelope := decodeJSON[errorEnvelope](t, ctx)
			if envelope.Error.Code != tc.code {
				t.Fatalf("code = %q, want %q", envelope.Error.Code, tc.code)
			}
			if envelope.Error.Message == "" {
				t.Fatal("message is empty")
			}
			if envelope.Error.RequestID == "" {
				t.Fatal("request id is empty")
			}
			if strings.Contains(string(ctx.Response.Body()), "top-secret-value") {
				t.Fatalf("request value leaked into the error: %q", ctx.Response.Body())
			}
		})
	}

	ctx := do(srv, fasthttp.MethodGet, "/empty", "")
	if got, want := ctx.Response.StatusCode(), fasthttp.StatusNoContent; got != want {
		t.Fatalf("status = %d, want %d", got, want)
	}
}

func TestReadiness(t *testing.T) {
	up := true

	// Probes are optional middleware, so they are wired in here like any other
	// middleware and driven through the same Handler() as production traffic.
	probes, err := health.New(health.Options{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("health.New: %v", err)
	}
	if err := probes.AddReadinessCheck("database", func(context.Context) error {
		if !up {
			return context.DeadlineExceeded
		}
		return nil
	}); err != nil {
		t.Fatalf("AddReadinessCheck: %v", err)
	}

	srv, err := apiserver.New(&apiserver.Options{
		ReadTimeout: time.Second,
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		Middleware:  []apiserver.Middleware{probes.Middleware()},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ctx := do(srv, fasthttp.MethodGet, "/readyz", "")
	if got, want := ctx.Response.StatusCode(), fasthttp.StatusOK; got != want {
		t.Fatalf("ready status = %d, want %d", got, want)
	}

	up = false
	ctx = do(srv, fasthttp.MethodGet, "/readyz", "")
	if got, want := ctx.Response.StatusCode(), fasthttp.StatusServiceUnavailable; got != want {
		t.Fatalf("failing ready status = %d, want %d", got, want)
	}

	// Liveness does not depend on checks.
	ctx = do(srv, fasthttp.MethodGet, "/healthz", "")
	if got, want := ctx.Response.StatusCode(), fasthttp.StatusOK; got != want {
		t.Fatalf("live status = %d, want %d", got, want)
	}
}
