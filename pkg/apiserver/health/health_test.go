package health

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

func newProber(t *testing.T, opts Options) *Prober {
	t.Helper()

	p, err := New(opts, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return p
}

// probe runs a request through the middleware and reports whether the request
// was passed to the next handler.
func probe(t *testing.T, p *Prober, method, path string) (*fasthttp.RequestCtx, bool) {
	t.Helper()

	var req fasthttp.Request
	req.Header.SetMethod(method)
	req.SetRequestURI(path)

	var ctx fasthttp.RequestCtx
	ctx.Init(&req, &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 50000}, nil)
	ctx.Response.Header.Set("X-Request-ID", "test-request-id")

	nextCalled := false
	next := func(*fasthttp.RequestCtx) { nextCalled = true }
	p.Middleware()(next)(&ctx)
	return &ctx, nextCalled
}

func decodeHealth(t *testing.T, ctx *fasthttp.RequestCtx) healthResponse {
	t.Helper()

	var body healthResponse
	if err := json.Unmarshal(ctx.Response.Body(), &body); err != nil {
		t.Fatalf("decode %q: %v", ctx.Response.Body(), err)
	}
	return body
}

func wantStatus(t *testing.T, ctx *fasthttp.RequestCtx, want int) {
	t.Helper()

	if got := ctx.Response.StatusCode(); got != want {
		t.Fatalf("status = %d, want %d (body %q)", got, want, ctx.Response.Body())
	}
}

func TestLiveness(t *testing.T) {
	p := newProber(t, Options{})

	ctx, nextCalled := probe(t, p, fasthttp.MethodGet, DefaultLivenessPath)
	if nextCalled {
		t.Fatal("liveness probe was passed to the next handler")
	}
	wantStatus(t, ctx, fasthttp.StatusOK)

	body := decodeHealth(t, ctx)
	if body.Status != "ok" {
		t.Fatalf("status = %q", body.Status)
	}
	if len(body.Checks) != 0 {
		t.Fatalf("checks = %v, want none", body.Checks)
	}
	if got := string(ctx.Response.Header.Peek("Cache-Control")); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
}

func TestReadinessWithoutChecks(t *testing.T) {
	p := newProber(t, Options{})

	ctx, _ := probe(t, p, fasthttp.MethodGet, DefaultReadinessPath)
	wantStatus(t, ctx, fasthttp.StatusOK)
	if body := decodeHealth(t, ctx); body.Status != "ok" {
		t.Fatalf("status = %q", body.Status)
	}
}

func TestReadinessWithChecks(t *testing.T) {
	p := newProber(t, Options{})
	if err := p.AddReadinessCheck("chain", func(ctx context.Context) error { return nil }); err != nil {
		t.Fatalf("add chain check: %v", err)
	}
	if err := p.AddReadinessCheck("nats", func(ctx context.Context) error {
		return errors.New("nats://user:secret@broker")
	}); err != nil {
		t.Fatalf("add nats check: %v", err)
	}

	ctx, _ := probe(t, p, fasthttp.MethodGet, DefaultReadinessPath)
	wantStatus(t, ctx, fasthttp.StatusServiceUnavailable)
	body := decodeHealth(t, ctx)
	if body.Status != "failing" {
		t.Fatalf("status = %q", body.Status)
	}
	if body.Checks["chain"] != "ok" || body.Checks["nats"] != "error" {
		t.Fatalf("checks = %v", body.Checks)
	}
	if bytes.Contains(ctx.Response.Body(), []byte("nats://user:secret@broker")) {
		t.Fatalf("check error leaked to client: %q", ctx.Response.Body())
	}
}

func TestReadinessAllChecksPass(t *testing.T) {
	p := newProber(t, Options{})
	for _, name := range []string{"chain", "nats"} {
		if err := p.AddReadinessCheck(name, func(ctx context.Context) error { return nil }); err != nil {
			t.Fatalf("add %s check: %v", name, err)
		}
	}

	ctx, _ := probe(t, p, fasthttp.MethodGet, DefaultReadinessPath)
	wantStatus(t, ctx, fasthttp.StatusOK)
	body := decodeHealth(t, ctx)
	if body.Checks["chain"] != "ok" || body.Checks["nats"] != "ok" {
		t.Fatalf("checks = %v", body.Checks)
	}
}

func TestReadinessTimeout(t *testing.T) {
	p := newProber(t, Options{Timeout: 50 * time.Millisecond})
	if err := p.AddReadinessCheck("slow", func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}); err != nil {
		t.Fatalf("add check: %v", err)
	}

	start := time.Now()
	ctx, _ := probe(t, p, fasthttp.MethodGet, DefaultReadinessPath)
	elapsed := time.Since(start)

	wantStatus(t, ctx, fasthttp.StatusServiceUnavailable)
	if elapsed > 2*time.Second {
		t.Fatalf("probe took %v, timeout was not enforced", elapsed)
	}
}

func TestReadinessCheckPanic(t *testing.T) {
	p := newProber(t, Options{})
	if err := p.AddReadinessCheck("broken", func(ctx context.Context) error {
		panic("boom")
	}); err != nil {
		t.Fatalf("add check: %v", err)
	}

	ctx, _ := probe(t, p, fasthttp.MethodGet, DefaultReadinessPath)
	wantStatus(t, ctx, fasthttp.StatusServiceUnavailable)
	if body := decodeHealth(t, ctx); body.Checks["broken"] != "error" {
		t.Fatalf("checks = %v", body.Checks)
	}
}

func TestReadinessDraining(t *testing.T) {
	p := newProber(t, Options{})
	p.SetDraining(true)

	ctx, _ := probe(t, p, fasthttp.MethodGet, DefaultReadinessPath)
	wantStatus(t, ctx, fasthttp.StatusServiceUnavailable)
	if body := decodeHealth(t, ctx); body.Checks["server"] != "draining" {
		t.Fatalf("checks = %v", body.Checks)
	}

	p.SetDraining(false)
	ctx, _ = probe(t, p, fasthttp.MethodGet, DefaultReadinessPath)
	wantStatus(t, ctx, fasthttp.StatusOK)
}

func TestErrMethodNotAllowed(t *testing.T) {
	p := newProber(t, Options{})

	ctx, nextCalled := probe(t, p, fasthttp.MethodPost, DefaultLivenessPath)
	if nextCalled {
		t.Fatal("probe request fell through to the next handler")
	}
	wantStatus(t, ctx, fasthttp.StatusMethodNotAllowed)
	if allow := string(ctx.Response.Header.Peek("Allow")); allow != "GET" {
		t.Fatalf("Allow = %q, want GET", allow)
	}

	var envelope errorEnvelope
	if err := json.Unmarshal(ctx.Response.Body(), &envelope); err != nil {
		t.Fatalf("decode %q: %v", ctx.Response.Body(), err)
	}
	if envelope.Error.Code != "method_not_allowed" {
		t.Fatalf("code = %q", envelope.Error.Code)
	}
	if envelope.Error.RequestID != "test-request-id" {
		t.Fatalf("request id = %q", envelope.Error.RequestID)
	}
}

func TestUnknownPathFallsThrough(t *testing.T) {
	p := newProber(t, Options{})

	ctx, nextCalled := probe(t, p, fasthttp.MethodGet, "/v1/codes")
	if !nextCalled {
		t.Fatal("non-probe request was not passed on")
	}
	if got := ctx.Response.StatusCode(); got != fasthttp.StatusOK {
		t.Fatalf("status = %d", got)
	}
	if len(ctx.Response.Body()) != 0 {
		t.Fatalf("body = %q, want empty", ctx.Response.Body())
	}
}

func TestCustomPaths(t *testing.T) {
	p := newProber(t, Options{LivenessPath: "/live", ReadinessPath: "/ready"})

	wantStatus(t, probeOnly(t, p, "/live"), fasthttp.StatusOK)
	wantStatus(t, probeOnly(t, p, "/ready"), fasthttp.StatusOK)

	if _, nextCalled := probe(t, p, fasthttp.MethodGet, DefaultLivenessPath); !nextCalled {
		t.Fatal("default path should fall through when custom paths are set")
	}
}

func probeOnly(t *testing.T, p *Prober, path string) *fasthttp.RequestCtx {
	t.Helper()
	ctx, _ := probe(t, p, fasthttp.MethodGet, path)
	return ctx
}

func TestNewValidation(t *testing.T) {
	cases := []struct {
		name string
		opts Options
	}{
		{"negative timeout", Options{Timeout: -time.Second}},
		{"relative liveness", Options{LivenessPath: "healthz"}},
		{"relative readiness", Options{ReadinessPath: "readyz"}},
		{"equal paths", Options{LivenessPath: "/ok", ReadinessPath: "/ok"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := New(tc.opts, nil); !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("New error = %v, want %v", err, ErrInvalidOptions)
			}
		})
	}
}

func TestDefaults(t *testing.T) {
	p := newProber(t, Options{})

	if p.livePath != DefaultLivenessPath || p.readyPath != DefaultReadinessPath {
		t.Fatalf("paths = %q, %q", p.livePath, p.readyPath)
	}
	if p.healthTimeout != DefaultTimeout {
		t.Fatalf("timeout = %v", p.healthTimeout)
	}
}

func TestAddReadinessCheckErrors(t *testing.T) {
	p := newProber(t, Options{})
	ok := func(ctx context.Context) error { return nil }

	if err := p.AddReadinessCheck("", ok); !errors.Is(err, ErrInvalidCheck) {
		t.Fatalf("empty name: %v", err)
	}
	if err := p.AddReadinessCheck("x", nil); !errors.Is(err, ErrInvalidCheck) {
		t.Fatalf("nil check: %v", err)
	}
	if err := p.AddReadinessCheck("x", ok); err != nil {
		t.Fatalf("first registration: %v", err)
	}
	if err := p.AddReadinessCheck("x", ok); !errors.Is(err, ErrInvalidCheck) {
		t.Fatalf("duplicate: %v", err)
	}
	if err := p.AddReadinessCheck(strings.Repeat("a", 65), ok); !errors.Is(err, ErrInvalidCheck) {
		t.Fatalf("long name: %v", err)
	}
}
