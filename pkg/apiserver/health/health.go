// Package health implements optional liveness and readiness probes for an
// apiserver server.
//
// Probes are not part of the core transport package. Build a Prober, pass its
// Middleware to apiserver.Options, and register checks:
//
//	probes, err := health.New(health.Options{}, logger)
//	if err != nil {
//		return err
//	}
//	srv, err := apiserver.New(apiserver.Options{
//		Addr:       ":8080",
//		ReadTimeout: 10 * time.Second,
//		Middleware: []apiserver.Middleware{probes.Middleware()},
//	})
//	probes.AddReadinessCheck("database", func(ctx context.Context) error {
//		return db.Ping(ctx)
//	})
//
// The middleware answers GET requests on the configured paths before the router
// sees them, so a probe shadows a route registered on the same path. Because it
// is ordinary middleware, everything registered in Options.Middleware around it
// still runs, including request IDs and access logging.
package health

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/valyala/fasthttp"

	"github.com/clue-protocol/clue-core/pkg/apiserver"
)

const (
	// DefaultLivenessPath is the liveness probe path.
	DefaultLivenessPath = "/healthz"
	// DefaultReadinessPath is the readiness probe path.
	DefaultReadinessPath = "/readyz"
	// DefaultTimeout bounds each readiness check when Options leaves it unset.
	DefaultTimeout = 2 * time.Second
)

// Check reports whether a dependency is ready. Returning an error marks the
// instance not ready; the error is logged but never sent to the client.
type Check func(ctx context.Context) error

// Options configures the probes. The zero value enables /healthz and /readyz
// with DefaultTimeout per check.
type Options struct {
	// LivenessPath defaults to DefaultLivenessPath. It must begin with "/".
	LivenessPath string
	// ReadinessPath defaults to DefaultReadinessPath. It must begin with "/"
	// and differ from LivenessPath.
	ReadinessPath string
	// Timeout bounds each readiness check. Default DefaultTimeout.
	Timeout time.Duration
}

// Prober serves liveness and readiness probes and is safe for concurrent use.
type Prober struct {
	logger        *slog.Logger
	livePath      string
	readyPath     string
	healthTimeout time.Duration

	mu     sync.RWMutex
	checks []namedCheck

	draining atomic.Bool
}

type namedCheck struct {
	name string
	fn   Check
}

// healthResponse is the body of both probes. It is deliberately a plain object
// rather than an error envelope, because probes are polled by infrastructure.
type healthResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks,omitempty"`
}

// errorEnvelope matches the envelope written by apiserver for probe failures.
type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

// New validates opts, applies defaults and returns a Prober. It performs no
// I/O and registers no routes.
func New(opts Options, logger *slog.Logger) (*Prober, error) {
	if opts.Timeout < 0 {
		return nil, fmt.Errorf("%w: Timeout must not be negative", ErrInvalidOptions)
	}
	if opts.Timeout == 0 {
		opts.Timeout = DefaultTimeout
	}

	live := opts.LivenessPath
	if live == "" {
		live = DefaultLivenessPath
	}
	ready := opts.ReadinessPath
	if ready == "" {
		ready = DefaultReadinessPath
	}
	if !strings.HasPrefix(live, "/") {
		return nil, fmt.Errorf("%w: LivenessPath must begin with /", ErrInvalidOptions)
	}
	if !strings.HasPrefix(ready, "/") {
		return nil, fmt.Errorf("%w: ReadinessPath must begin with /", ErrInvalidOptions)
	}
	if live == ready {
		return nil, fmt.Errorf("%w: probe paths must differ", ErrInvalidOptions)
	}
	if logger == nil {
		logger = slog.Default()
	}

	return &Prober{
		logger:        logger,
		livePath:      live,
		readyPath:     ready,
		healthTimeout: opts.Timeout,
	}, nil
}

// Middleware returns the probe middleware. Pass it in apiserver.Options.
// Requests for other paths are passed to the next handler untouched.
func (p *Prober) Middleware() apiserver.Middleware {
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			if p.serve(ctx) {
				return
			}
			next(ctx)
		}
	}
}

// AddReadinessCheck registers a named readiness dependency. Checks run in
// parallel on every readiness probe and must be cheap: a cached status, not a
// fresh network round trip. Names must be non-empty, unique and shorter than
// 64 bytes. It is safe to call while probes are being served.
func (p *Prober) AddReadinessCheck(name string, fn Check) error {
	if name == "" {
		return fmt.Errorf("%w: readiness check name must not be empty", ErrInvalidCheck)
	}
	if len(name) > 64 {
		return fmt.Errorf("%w: readiness check name %q is too long", ErrInvalidCheck, name)
	}
	if fn == nil {
		return fmt.Errorf("%w: readiness check %q has no function", ErrInvalidCheck, name)
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	for _, check := range p.checks {
		if check.name == name {
			return fmt.Errorf("%w: duplicate readiness check %q", ErrInvalidCheck, name)
		}
	}
	p.checks = append(p.checks, namedCheck{name: name, fn: fn})
	return nil
}

// SetDraining makes readiness report 503 until it is cleared. Call it before a
// graceful shutdown so load balancers stop sending new traffic.
func (p *Prober) SetDraining(draining bool) { p.draining.Store(draining) }

func (p *Prober) snapshot() []namedCheck {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return append([]namedCheck(nil), p.checks...)
}

// serve answers a probe and reports whether it handled the request.
func (p *Prober) serve(ctx *fasthttp.RequestCtx) bool {
	path := string(ctx.Path())
	readiness := false
	switch path {
	case p.livePath:
	case p.readyPath:
		readiness = true
	default:
		return false
	}

	if string(ctx.Method()) != fasthttp.MethodGet {
		ctx.Response.Header.Set("Allow", fasthttp.MethodGet)
		p.writeError(ctx, fasthttp.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return true
	}

	if !readiness {
		p.writeHealth(ctx, fasthttp.StatusOK, healthResponse{Status: "ok"})
		return true
	}
	p.serveReadiness(ctx)
	return true
}

func (p *Prober) serveReadiness(ctx *fasthttp.RequestCtx) {
	if p.draining.Load() {
		p.writeHealth(ctx, fasthttp.StatusServiceUnavailable, healthResponse{
			Status: "failing",
			Checks: map[string]string{"server": "draining"},
		})
		return
	}

	checks := p.snapshot()
	if len(checks) == 0 {
		p.writeHealth(ctx, fasthttp.StatusOK, healthResponse{Status: "ok"})
		return
	}

	results := make(map[string]string, len(checks))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, check := range checks {
		wg.Add(1)
		go func(check namedCheck) {
			defer wg.Done()
			status := p.runCheck(ctx, check)
			mu.Lock()
			results[check.name] = status
			mu.Unlock()
		}(check)
	}
	wg.Wait()

	response := healthResponse{Status: "ok", Checks: results}
	status := fasthttp.StatusOK
	for _, result := range results {
		if result != "ok" {
			response.Status = "failing"
			status = fasthttp.StatusServiceUnavailable
			break
		}
	}
	p.writeHealth(ctx, status, response)
}

// runCheck runs one readiness check with its own timeout, isolating panics so a
// broken dependency cannot crash the process.
func (p *Prober) runCheck(reqCtx *fasthttp.RequestCtx, check namedCheck) (status string) {
	status = "error"
	defer func() {
		if recovered := recover(); recovered != nil {
			p.logger.Error("readiness check panic",
				"check", check.name,
				"panic", recovered,
				"request_id", requestID(reqCtx),
			)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), p.healthTimeout)
	defer cancel()

	if err := check.fn(ctx); err != nil {
		p.logger.Warn("readiness check failed",
			"check", check.name,
			"error", err,
			"request_id", requestID(reqCtx),
		)
		return "error"
	}
	return "ok"
}

func (p *Prober) writeHealth(ctx *fasthttp.RequestCtx, status int, response healthResponse) {
	ctx.Response.Header.Set("Cache-Control", "no-store")
	if err := writeJSON(ctx, status, response); err != nil {
		p.logger.Error("encode health response", "error", err, "request_id", requestID(ctx))
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
	}
}

func (p *Prober) writeError(ctx *fasthttp.RequestCtx, status int, code, message string) {
	ctx.Response.Header.Set("Cache-Control", "no-store")
	body := errorEnvelope{Error: errorBody{
		Code:      code,
		Message:   message,
		RequestID: requestID(ctx),
	}}
	if err := writeJSON(ctx, status, body); err != nil {
		p.logger.Error("encode probe error", "error", err, "request_id", requestID(ctx))
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
	}
}

func writeJSON(ctx *fasthttp.RequestCtx, status int, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("health: encode response: %w", err)
	}
	body = append(body, '\n')
	ctx.SetStatusCode(status)
	ctx.Response.Header.SetContentType("application/json")
	ctx.SetBody(body)
	return nil
}

// requestID reads the header apiserver's request-ID middleware set before the
// probe middleware runs.
func requestID(ctx *fasthttp.RequestCtx) string {
	return string(ctx.Response.Header.Peek("X-Request-ID"))
}
