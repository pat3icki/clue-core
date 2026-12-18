package apiserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/valyala/fasthttp"
)

func newTestServer(t *testing.T, opts *Options) *Server {
	t.Helper()
	if opts == nil {
		opts = DefaultOption()
	}
	if opts.ReadTimeout == 0 {
		opts.ReadTimeout = time.Second
	}
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	srv, err := New(opts)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return srv
}

func newCtx(method, path string, body []byte, headers ...string) *fasthttp.RequestCtx {
	var req fasthttp.Request
	req.Header.SetMethod(method)
	req.SetRequestURI(path)
	if body != nil {
		req.SetBody(body)
		req.Header.SetContentType("application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}

	var ctx fasthttp.RequestCtx
	ctx.Init(&req, &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 54321}, nil)
	return &ctx
}

func do(srv *Server, method, path string, body []byte, headers ...string) *fasthttp.RequestCtx {
	ctx := newCtx(method, path, body, headers...)
	srv.Handler()(ctx)
	return ctx
}

func decodeBody[T any](t *testing.T, ctx *fasthttp.RequestCtx) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(ctx.Response.Body(), &value); err != nil {
		t.Fatalf("decode response %q: %v", ctx.Response.Body(), err)
	}
	return value
}

func errorBodyOf(t *testing.T, ctx *fasthttp.RequestCtx) errorBody {
	t.Helper()
	return decodeBody[errorEnvelope](t, ctx).Error
}

func wantStatus(t *testing.T, ctx *fasthttp.RequestCtx, want int) {
	t.Helper()
	if got := ctx.Response.StatusCode(); got != want {
		t.Fatalf("status = %d, want %d (body %q)", got, want, ctx.Response.Body())
	}
}

func jsonBytes(t *testing.T, v any) Bytes {
	t.Helper()
	b := Bytes{ContentType: ContentTypeJSON}
	if err := b.Encode(v); err != nil {
		t.Fatalf("encode: %v", err)
	}
	return b
}

func TestEndpointJSON(t *testing.T) {
	srv := newTestServer(t, nil)
	srv.Get("/v1/ping", func(c *Context) (Response, *Error) {
		return Response{Bytes: jsonBytes(t, map[string]string{"pong": "1"})}, ErrNone
	})

	ctx := do(srv, fasthttp.MethodGet, "/v1/ping", nil)
	wantStatus(t, ctx, fasthttp.StatusOK)
	if got := string(ctx.Response.Header.ContentType()); got != "application/json" {
		t.Fatalf("content type = %q, want application/json", got)
	}
	if got := string(ctx.Response.Body()); got != "{\"pong\":\"1\"}\n" {
		t.Fatalf("body = %q", got)
	}
	if id := string(ctx.Response.Header.Peek("X-Request-ID")); len(id) < 8 {
		t.Fatalf("request id = %q, want at least 8 characters", id)
	}
}

func TestEndpointNoContent(t *testing.T) {
	srv := newTestServer(t, nil)
	srv.Post("/v1/noop", func(c *Context) (Response, *Error) { return Response{}, ErrNone })

	ctx := do(srv, fasthttp.MethodPost, "/v1/noop", nil)
	wantStatus(t, ctx, fasthttp.StatusNoContent)
	if len(ctx.Response.Body()) != 0 {
		t.Fatalf("body = %q, want empty", ctx.Response.Body())
	}
}

func TestBytesDetectContentType(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want ContentType
	}{
		{"json object", []byte(`{"a":1}`), ContentTypeJSON},
		{"json array", []byte(`[1,2]`), ContentTypeJSON},
		{"unknown xml", []byte(`<note><to>T</to></note>`), ""},
		{"unknown text", []byte(`hello world`), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := Bytes{Data: tc.data}
			if got := b.DetectContentType(); got != tc.want {
				t.Fatalf("DetectContentType()=%q want %q", got, tc.want)
			}
			if b.ContentType != tc.want {
				t.Fatalf("ContentType=%q want %q", b.ContentType, tc.want)
			}
		})
	}
}

func TestDecodeBytesJSON(t *testing.T) {
	type payload struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}

	cases := []struct {
		name       string
		body       []byte
		headers    []string
		limit      int
		strict     []ContentType
		wantStatus int
		wantCode   string
	}{
		{name: "valid", body: []byte(`{"name":"a","count":2}`), wantStatus: fasthttp.StatusOK},
		{name: "unknown field", body: []byte(`{"name":"a","extra":1}`), wantStatus: fasthttp.StatusBadRequest, wantCode: "invalid_json"},
		{name: "trailing value", body: []byte(`{"name":"a"} {"name":"b"}`), wantStatus: fasthttp.StatusBadRequest, wantCode: "invalid_json"},
		{name: "empty body", body: []byte{}, wantStatus: fasthttp.StatusBadRequest, wantCode: "invalid_json"},
		{name: "wrong field type", body: []byte(`{"count":"x"}`), wantStatus: fasthttp.StatusBadRequest, wantCode: "invalid_json"},
		{name: "malformed", body: []byte(`{"name":`), wantStatus: fasthttp.StatusBadRequest, wantCode: "invalid_json"},
		{name: "wrong content type strict", body: []byte(`{"name":"a"}`), headers: []string{"Content-Type", "text/plain"}, strict: []ContentType{ContentTypeJSON}, wantStatus: fasthttp.StatusUnsupportedMediaType, wantCode: "unsupported_media_type"},
		// strict not enforced means Bytes() accepts the content type; decoding is still content-type aware.
		{name: "wrong content type not enforced", body: []byte(`{"name":"a"}`), headers: []string{"Content-Type", "text/plain"}, wantStatus: fasthttp.StatusBadRequest, wantCode: "invalid_json"},
		{name: "body over limit", body: []byte(`{"name":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`), limit: 16, wantStatus: fasthttp.StatusRequestEntityTooLarge, wantCode: "payload_too_large"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := DefaultOption()
			if tc.limit > 0 {
				opts.MaxRequestBodySize = tc.limit
			}
			opts.StrictContentTypes = tc.strict
			srv := newTestServer(t, opts)
			srv.Post("/decode", func(c *Context) (Response, *Error) {
				b, err := c.Bytes()
				if err != nil {
					return Response{}, err
				}
				var value payload
				if derr := b.Decode(&value); derr != nil {
					return Response{}, ErrBadRequest("invalid_json", derr.Error())
				}
				return Response{Bytes: jsonBytes(t, value)}, ErrNone
			})

			ctx := do(srv, fasthttp.MethodPost, "/decode", tc.body, tc.headers...)
			wantStatus(t, ctx, tc.wantStatus)
			if tc.wantCode == "" {
				return
			}
			body := errorBodyOf(t, ctx)
			if body.Code != tc.wantCode {
				t.Fatalf("code = %q, want %q", body.Code, tc.wantCode)
			}
			if body.Message == "" {
				t.Fatal("error message is empty")
			}
		})
	}
}

func TestErrorMapping(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{
			name:   "bad request",
			err:    ErrBadRequest("org_required", "org_address is required"),
			status: fasthttp.StatusBadRequest,
			code:   "org_required",
		},
		{
			name:   "unauthorized",
			err:    ErrUnauthorized("missing_token", "a token is required"),
			status: fasthttp.StatusUnauthorized,
			code:   "missing_token",
		},
		{
			name:   "custom status",
			err:    &Error{Status: 418, Code: "teapot", Message: "short and stout"},
			status: 418,
			code:   "teapot",
		},
		{
			name:   "internal hides cause",
			err:    ErrInternal(errors.New("secret detail")),
			status: fasthttp.StatusInternalServerError,
			code:   "internal",
		},
		{
			name:   "empty code and message default",
			err:    &Error{Status: fasthttp.StatusForbidden},
			status: fasthttp.StatusForbidden,
			code:   "forbidden",
		},
		{
			name:   "deadline mapped by server",
			err:    ErrInternal(context.DeadlineExceeded),
			status: fasthttp.StatusInternalServerError,
			code:   "internal",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := newTestServer(t, nil)
			srv.Get("/fail", func(c *Context) (Response, *Error) {
				if e, ok := tc.err.(*Error); ok {
					return Response{}, e
				}
				// Endpoint contract is (Bytes, *Error); plain errors are wrapped.
				return Response{}, ErrInternal(tc.err)
			})

			ctx := do(srv, fasthttp.MethodGet, "/fail", nil)
			wantStatus(t, ctx, tc.status)
			body := errorBodyOf(t, ctx)
			if body.Code != tc.code {
				t.Fatalf("code = %q, want %q", body.Code, tc.code)
			}
			if body.RequestID == "" {
				t.Fatal("error envelope has no request id")
			}
			if got := string(ctx.Response.Header.Peek("X-Request-ID")); got != body.RequestID {
				t.Fatalf("header request id %q != body request id %q", got, body.RequestID)
			}
			if strings.Contains(string(ctx.Response.Body()), "secret detail") {
				t.Fatalf("internal cause leaked: %q", ctx.Response.Body())
			}
		})
	}
}

func TestErrorHelpers(t *testing.T) {
	cases := []struct {
		name   string
		err    *Error
		status int
	}{
		{"bad request", ErrBadRequest("c", "m"), fasthttp.StatusBadRequest},
		{"unauthorized", ErrUnauthorized("c", "m"), fasthttp.StatusUnauthorized},
		{"forbidden", ErrForbidden("c", "m"), fasthttp.StatusForbidden},
		{"not found", ErrNotFound("c", "m"), fasthttp.StatusNotFound},
		{"method not allowed", ErrMethodNotAllowed("c", "m"), fasthttp.StatusMethodNotAllowed},
		{"payload too large", ErrPayloadTooLarge("c", "m"), fasthttp.StatusRequestEntityTooLarge},
		{"unsupported media type", ErrUnsupportedMediaType("c", "m"), fasthttp.StatusUnsupportedMediaType},
		{"too many requests", ErrTooManyRequests("c", "m"), fasthttp.StatusTooManyRequests},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err.Status != tc.status {
				t.Fatalf("status = %d, want %d", tc.err.Status, tc.status)
			}
			if tc.err.Code != "c" || tc.err.Message != "m" {
				t.Fatalf("code/message = %q/%q", tc.err.Code, tc.err.Message)
			}
		})
	}
}

func TestErrorString(t *testing.T) {
	cause := errors.New("cause")

	cases := []struct {
		name string
		err  *Error
		want string
	}{
		{"code only", &Error{Code: "c"}, "apiserver: c"},
		{"default code", &Error{}, "apiserver: error"},
		{"message", &Error{Code: "c", Message: "m"}, "apiserver: c: m"},
		{"cause", &Error{Code: "c", Err: cause}, "apiserver: c: cause"},
		{"message and cause", &Error{Code: "c", Message: "m", Err: cause}, "apiserver: c: m: cause"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.err.Error(); got != tc.want {
				t.Fatalf("Error() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestErrorWithCause(t *testing.T) {
	cause := errors.New("cause")
	base := ErrBadRequest("c", "m")
	withCause := base.WithCause(cause)

	if !errors.Is(withCause, cause) {
		t.Fatal("WithCause did not wrap the cause")
	}
	if withCause == base {
		t.Fatal("WithCause mutated the original")
	}
	if base.Err != nil {
		t.Fatalf("original got a cause: %v", base.Err)
	}
	if withCause.Status != base.Status || withCause.Code != base.Code || withCause.Message != base.Message {
		t.Fatalf("WithCause changed client fields: %+v", withCause)
	}
}

func TestRoutingErrors(t *testing.T) {
	srv := newTestServer(t, nil)
	srv.Get("/v1/thing", func(c *Context) (Response, *Error) {
		return Response{Bytes: Bytes{ContentType: ContentTypeJSON, Data: []byte("\"ok\"\n")}}, ErrNone
	})

	ctx := do(srv, fasthttp.MethodGet, "/v1/missing", nil)
	wantStatus(t, ctx, fasthttp.StatusNotFound)
	if body := errorBodyOf(t, ctx); body.Code != "not_found" {
		t.Fatalf("code = %q, want not_found", body.Code)
	}

	ctx = do(srv, fasthttp.MethodPost, "/v1/thing", nil)
	wantStatus(t, ctx, fasthttp.StatusMethodNotAllowed)
	if body := errorBodyOf(t, ctx); body.Code != "method_not_allowed" {
		t.Fatalf("code = %q, want method_not_allowed", body.Code)
	}
	if allow := string(ctx.Response.Header.Peek("Allow")); !strings.Contains(allow, "GET") {
		t.Fatalf("Allow = %q, want it to list GET", allow)
	}
}

func TestPanicRecovery(t *testing.T) {
	srv := newTestServer(t, nil)
	srv.Get("/panic", func(c *Context) (Response, *Error) { panic("boom") })
	srv.Get("/ok", func(c *Context) (Response, *Error) {
		return Response{Bytes: Bytes{ContentType: ContentTypeJSON, Data: []byte("\"ok\"\n")}}, ErrNone
	})

	ctx := do(srv, fasthttp.MethodGet, "/panic", nil)
	wantStatus(t, ctx, fasthttp.StatusInternalServerError)
	if body := errorBodyOf(t, ctx); body.Code != "internal" {
		t.Fatalf("code = %q, want internal", body.Code)
	}

	ctx = do(srv, fasthttp.MethodGet, "/ok", nil)
	wantStatus(t, ctx, fasthttp.StatusOK)
}

func TestRequestID(t *testing.T) {
	srv := newTestServer(t, nil)
	srv.Get("/id", func(c *Context) (Response, *Error) {
		return Response{Bytes: jsonBytes(t, map[string]string{"id": c.RequestID()})}, ErrNone
	})

	ctx := do(srv, fasthttp.MethodGet, "/id", nil, "X-Request-ID", "abcdefgh")
	body := decodeBody[map[string]string](t, ctx)
	if body["id"] != "abcdefgh" {
		t.Fatalf("request id = %q, want abcdefgh", body["id"])
	}
	if got := string(ctx.Response.Header.Peek("X-Request-ID")); got != "abcdefgh" {
		t.Fatalf("response request id = %q", got)
	}

	ctx = do(srv, fasthttp.MethodGet, "/id", nil, "X-Request-ID", "not valid!")
	body = decodeBody[map[string]string](t, ctx)
	if body["id"] == "not valid!" || len(body["id"]) < 8 {
		t.Fatalf("malformed request id was not replaced: %q", body["id"])
	}
}

func TestTrustProxyHeaders(t *testing.T) {
	var trusted bytes.Buffer
	srv := newTestServer(t, &Options{
		ReadTimeout:       time.Second,
		Logger:            slog.New(slog.NewTextHandler(&trusted, nil)),
		TrustProxyHeaders: true,
	})
	srv.Get("/ip", func(c *Context) (Response, *Error) { return Response{}, ErrNone })

	do(srv, fasthttp.MethodGet, "/ip", nil, "X-Forwarded-For", "203.0.113.9, 10.0.0.7")
	if !strings.Contains(trusted.String(), "10.0.0.7") {
		t.Fatalf("trusted proxy client ip missing from log: %s", trusted.String())
	}

	var untrusted bytes.Buffer
	srv = newTestServer(t, &Options{
		ReadTimeout:       time.Second,
		Logger:            slog.New(slog.NewTextHandler(&untrusted, nil)),
		TrustProxyHeaders: false,
	})
	srv.Get("/ip", func(c *Context) (Response, *Error) { return Response{}, ErrNone })

	do(srv, fasthttp.MethodGet, "/ip", nil, "X-Forwarded-For", "203.0.113.9, 10.0.0.7")
	if strings.Contains(untrusted.String(), "10.0.0.7") {
		t.Fatalf("untrusted forwarding header was used: %s", untrusted.String())
	}
}

func TestParseErrorHandler(t *testing.T) {
	srv := newTestServer(t, nil)

	t.Run("body too large", func(t *testing.T) {
		ctx := newCtx(fasthttp.MethodPost, "/x", []byte("body"))
		srv.http.ErrorHandler(ctx, fasthttp.ErrBodyTooLarge)
		wantStatus(t, ctx, fasthttp.StatusRequestEntityTooLarge)
		if body := errorBodyOf(t, ctx); body.Code != "payload_too_large" {
			t.Fatalf("code = %q", body.Code)
		}
		if id := string(ctx.Response.Header.Peek("X-Request-ID")); len(id) < 8 {
			t.Fatalf("request id = %q", id)
		}
	})

	t.Run("headers too large", func(t *testing.T) {
		ctx := newCtx(fasthttp.MethodGet, "/x", nil)
		srv.http.ErrorHandler(ctx, &fasthttp.ErrSmallBuffer{})
		wantStatus(t, ctx, fasthttp.StatusRequestHeaderFieldsTooLarge)
		if body := errorBodyOf(t, ctx); body.Code != "headers_too_large" {
			t.Fatalf("code = %q", body.Code)
		}
	})

	t.Run("malformed request", func(t *testing.T) {
		ctx := newCtx(fasthttp.MethodGet, "/x", nil)
		srv.http.ErrorHandler(ctx, io.ErrUnexpectedEOF)
		wantStatus(t, ctx, fasthttp.StatusBadRequest)
		if body := errorBodyOf(t, ctx); body.Code != "invalid_request" {
			t.Fatalf("code = %q", body.Code)
		}
	})
}

func TestOptionsValidation(t *testing.T) {
	cases := []struct {
		name string
		opts *Options
	}{
		{name: "missing read timeout", opts: &Options{}},
		{name: "negative write timeout", opts: &Options{ReadTimeout: time.Second, WriteTimeout: -time.Second}},
		{name: "negative shutdown timeout", opts: &Options{ReadTimeout: time.Second, ShutdownTimeout: -time.Second}},
		{name: "negative body size", opts: &Options{ReadTimeout: time.Second, MaxRequestBodySize: -1}},
		{name: "small read buffer", opts: &Options{ReadTimeout: time.Second, ReadBufferSize: 64}},
		{name: "bad protocol", opts: &Options{ReadTimeout: time.Second, Protocol: "http3"}},
		{name: "empty strict content type", opts: &Options{ReadTimeout: time.Second, StrictContentTypes: []ContentType{""}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := New(tc.opts); !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("err = %v, want ErrInvalidOptions", err)
			}
		})
	}
}

func TestEndpointEncodeError(t *testing.T) {
	srv := newTestServer(t, nil)
	srv.Get("/unencodable", func(c *Context) (Response, *Error) {
		return Response{Bytes: Bytes{ContentType: ContentTypeJSON, Data: []byte("not-json")}}, ErrNone
	})

	ctx := do(srv, fasthttp.MethodGet, "/unencodable", nil)
	wantStatus(t, ctx, fasthttp.StatusInternalServerError)
	if body := errorBodyOf(t, ctx); body.Code != "internal" {
		t.Fatalf("code = %q, want internal", body.Code)
	}
}

func TestContextContext(t *testing.T) {
	srv := newTestServer(t, nil)
	srv.Get("/ctx", func(c *Context) (Response, *Error) {
		reqCtx := c.Context()
		if reqCtx == nil {
			return Response{}, ErrInternal(errors.New("nil request context"))
		}
		select {
		case <-reqCtx.Done():
			return Response{}, ErrInternal(errors.New("request context already done"))
		default:
		}
		return Response{Bytes: jsonBytes(t, map[string]string{"ok": "1"})}, ErrNone
	})

	ctx := do(srv, fasthttp.MethodGet, "/ctx", nil)
	wantStatus(t, ctx, fasthttp.StatusOK)
}

func TestDefaultCode(t *testing.T) {
	cases := []struct {
		status int
		code   string
	}{
		{fasthttp.StatusBadRequest, "invalid_request"},
		{fasthttp.StatusUnauthorized, "unauthorized"},
		{fasthttp.StatusForbidden, "forbidden"},
		{fasthttp.StatusNotFound, "not_found"},
		{fasthttp.StatusMethodNotAllowed, "method_not_allowed"},
		{fasthttp.StatusRequestTimeout, "request_timeout"},
		{fasthttp.StatusRequestEntityTooLarge, "payload_too_large"},
		{fasthttp.StatusUnsupportedMediaType, "unsupported_media_type"},
		{fasthttp.StatusTooManyRequests, "too_many_requests"},
		{fasthttp.StatusServiceUnavailable, "unavailable"},
		{fasthttp.StatusGatewayTimeout, "timeout"},
		{599, "error"},
	}

	for _, tc := range cases {
		if got := defaultCode(tc.status); got != tc.code {
			t.Fatalf("defaultCode(%d) = %q, want %q", tc.status, got, tc.code)
		}
	}
}

func TestDefaults(t *testing.T) {
	srv := newTestServer(t, nil)
	if srv.opts.ShutdownTimeout != defaultShutdownTimeout {
		t.Fatalf("shutdown timeout = %v", srv.opts.ShutdownTimeout)
	}
	if srv.opts.MaxRequestBodySize != defaultMaxRequestBodySize {
		t.Fatalf("max body = %d", srv.opts.MaxRequestBodySize)
	}
	if srv.opts.ReadBufferSize != defaultReadBufferSize {
		t.Fatalf("read buffer = %d", srv.opts.ReadBufferSize)
	}
	if srv.opts.ServerName != defaultServerName {
		t.Fatalf("server name = %q", srv.opts.ServerName)
	}
}
