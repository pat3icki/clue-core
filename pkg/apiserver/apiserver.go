package apiserver

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync/atomic"
	"time"

	"github.com/fasthttp/router"
	"github.com/valyala/fasthttp"
)

const (
	// ProtocolHTTP1 serves HTTP/1.1 using fasthttp.
	ProtocolHTTP1 = "http1"
	// ProtocolHTTP2 serves HTTP/2 using fasthttp/http2.
	ProtocolHTTP2 = "http2"

	defaultShutdownTimeout    = 10 * time.Second
	defaultReadTimeout        = 10 * time.Second
	defaultMaxRequestBodySize = 64 << 10
	defaultReadBufferSize     = 8 << 10
	defaultServerName         = "clue"
	minimumReadBufferSize     = 1024
)

// Options configures a Server. A nil *Options passed to New uses
// DefaultOption(). Use Check to validate options.
type Options struct {
	// ReadTimeout bounds reading an entire request, headers and body.
	// fasthttp has no separate header-read timeout, so this is the slow-client
	// guard.
	ReadTimeout time.Duration
	// WriteTimeout bounds writing a response. Zero disables the timeout.
	WriteTimeout time.Duration
	// IdleTimeout bounds an idle keep-alive connection. Zero disables it.
	IdleTimeout time.Duration
	// ShutdownTimeout bounds graceful shutdown.
	ShutdownTimeout time.Duration
	// MaxRequestBodySize caps request bodies in bytes.
	MaxRequestBodySize int
	// ReadBufferSize caps the request line and headers in bytes. Requests that
	// do not fit are rejected with 431.
	ReadBufferSize int
	// ServerName is sent in the Server header.
	ServerName string
	// Logger receives access and error logs.
	Logger *slog.Logger
	// TrustProxyHeaders makes the server read the client IP from
	// X-Forwarded-For and X-Real-IP. Enable only behind a trusted proxy.
	TrustProxyHeaders bool
	// Middleware runs for every routed request, after the built-in middleware.
	// It can wrap or short-circuit the router. Optional health probes are
	// supplied by pkg/apiserver/health as one of these middleware.
	Middleware []Middleware
	// ContentType is the default response content type when a handler does not
	// set one. Default is application/json.
	ContentType ContentType
	// StrictContentTypes is an allowlist of accepted request content types.
	// When empty or nil, request content type is not enforced.
	StrictContentTypes []ContentType
	// Protocol selects the HTTP protocol implementation. Default is HTTP/2.
	Protocol string

	// TLSConfig enables TLS when serving.
	TLSConfig *tls.Config
	// Concurrency is the maximum number of concurrent connections. Zero uses fasthttp default.
	Concurrency int
	// MaxConnsPerIP limits concurrent connections per client IP. Zero disables the limit.
	MaxConnsPerIP int
	// MaxRequestsPerConn limits requests served per keep-alive connection. Zero disables the limit.
	MaxRequestsPerConn int
	// MaxKeepaliveDuration is the maximum keep-alive connection lifetime. Zero uses fasthttp default.
	MaxKeepaliveDuration time.Duration
	// DisableKeepalive disables HTTP keep-alive.
	DisableKeepalive bool
	// StreamRequestBody streams request bodies instead of buffering them fully.
	StreamRequestBody bool
	// ReduceMemoryUsage trades CPU for lower memory usage.
	ReduceMemoryUsage bool
}

// DefaultOption returns fully usable default options.
func DefaultOption() *Options {
	return &Options{
		ReadTimeout:        defaultReadTimeout,
		ShutdownTimeout:    defaultShutdownTimeout,
		MaxRequestBodySize: defaultMaxRequestBodySize,
		ReadBufferSize:     defaultReadBufferSize,
		ServerName:         defaultServerName,
		Logger:             slog.Default(),
		ContentType:        ContentTypeJSON,
		Protocol:           ProtocolHTTP2,
	}
}

// Check validates and normalizes options.
func (o *Options) Check() error {
	if o == nil {
		return fmt.Errorf("%w: options are required", ErrInvalidOptions)
	}
	if o.ReadTimeout <= 0 {
		return fmt.Errorf("%w: ReadTimeout must be positive", ErrInvalidOptions)
	}
	if o.WriteTimeout < 0 {
		return fmt.Errorf("%w: WriteTimeout must not be negative", ErrInvalidOptions)
	}
	if o.IdleTimeout < 0 {
		return fmt.Errorf("%w: IdleTimeout must not be negative", ErrInvalidOptions)
	}
	if o.ShutdownTimeout < 0 {
		return fmt.Errorf("%w: ShutdownTimeout must not be negative", ErrInvalidOptions)
	}
	if o.MaxRequestBodySize < 0 {
		return fmt.Errorf("%w: MaxRequestBodySize must not be negative", ErrInvalidOptions)
	}
	if o.ReadBufferSize < 0 {
		return fmt.Errorf("%w: ReadBufferSize must not be negative", ErrInvalidOptions)
	}
	if o.ShutdownTimeout == 0 {
		o.ShutdownTimeout = defaultShutdownTimeout
	}
	if o.MaxRequestBodySize == 0 {
		o.MaxRequestBodySize = defaultMaxRequestBodySize
	}
	if o.ReadBufferSize == 0 {
		o.ReadBufferSize = defaultReadBufferSize
	}
	if o.ReadBufferSize < minimumReadBufferSize {
		return fmt.Errorf("%w: ReadBufferSize must be at least %d", ErrInvalidOptions, minimumReadBufferSize)
	}
	if o.Concurrency < 0 {
		return fmt.Errorf("%w: Concurrency must not be negative", ErrInvalidOptions)
	}
	if o.MaxConnsPerIP < 0 {
		return fmt.Errorf("%w: MaxConnsPerIP must not be negative", ErrInvalidOptions)
	}
	if o.MaxRequestsPerConn < 0 {
		return fmt.Errorf("%w: MaxRequestsPerConn must not be negative", ErrInvalidOptions)
	}
	if o.MaxKeepaliveDuration < 0 {
		return fmt.Errorf("%w: MaxKeepaliveDuration must not be negative", ErrInvalidOptions)
	}
	if o.ServerName == "" {
		o.ServerName = defaultServerName
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if o.ContentType == "" {
		o.ContentType = ContentTypeJSON
	}
	if o.Protocol == "" {
		o.Protocol = ProtocolHTTP2
	}
	switch o.Protocol {
	case ProtocolHTTP1, ProtocolHTTP2:
	default:
		return fmt.Errorf("%w: Protocol must be %q or %q", ErrInvalidOptions, ProtocolHTTP1, ProtocolHTTP2)
	}
	for i, ct := range o.StrictContentTypes {
		if normalizeContentType(ct) == "" {
			return fmt.Errorf("%w: StrictContentTypes[%d] must not be empty", ErrInvalidOptions, i)
		}
	}
	return nil
}

// Server is an HTTP API server. Create one with New, register routes, then call
// Serve.
type Server struct {
	opts    Options
	logger  *slog.Logger
	router  *router.Router
	http    *fasthttp.Server
	chain   fasthttp.RequestHandler
	handler fasthttp.RequestHandler

	contentType        ContentType
	strictContentTypes []ContentType

	started atomic.Bool
}

// New validates opts, applies defaults and returns a server that is ready for
// route registration. It never performs network I/O.
func New(opts *Options) (*Server, error) {
	var o Options
	if opts == nil {
		o = *DefaultOption()
	} else {
		o = *opts
		o.StrictContentTypes = append([]ContentType(nil), opts.StrictContentTypes...)
		o.Middleware = append([]Middleware(nil), opts.Middleware...)
	}
	if err := o.Check(); err != nil {
		return nil, err
	}

	s := &Server{
		opts:               o,
		logger:             o.Logger,
		router:             router.New(),
		contentType:        o.ContentType,
		strictContentTypes: append([]ContentType(nil), o.StrictContentTypes...),
	}

	s.router.RedirectTrailingSlash = false
	s.router.RedirectFixedPath = false
	s.router.SaveMatchedRoutePath = true
	s.router.HandleMethodNotAllowed = true
	s.router.HandleOPTIONS = true
	s.router.NotFound = func(ctx *fasthttp.RequestCtx) {
		writeError(ctx, ErrNotFound("not_found", "route not found"), requestIDFrom(ctx))
	}
	s.router.MethodNotAllowed = func(ctx *fasthttp.RequestCtx) {
		writeError(ctx, ErrMethodNotAllowed("method_not_allowed", "method not allowed"), requestIDFrom(ctx))
	}

	s.chain = s.accessLog(applyMiddleware(o.Middleware, s.router.Handler))
	s.handler = recoverer(s.logger)(requestID(realIP(o.TrustProxyHeaders)(s.chain)))

	s.http = &fasthttp.Server{
		Name:                 o.ServerName,
		Handler:              s.handler,
		ErrorHandler:         s.handleParseError,
		ReadTimeout:          o.ReadTimeout,
		WriteTimeout:         o.WriteTimeout,
		IdleTimeout:          o.IdleTimeout,
		MaxRequestBodySize:   o.MaxRequestBodySize,
		ReadBufferSize:       o.ReadBufferSize,
		Concurrency:          o.Concurrency,
		MaxConnsPerIP:        o.MaxConnsPerIP,
		MaxRequestsPerConn:   o.MaxRequestsPerConn,
		MaxKeepaliveDuration: o.MaxKeepaliveDuration,
		DisableKeepalive:     o.DisableKeepalive,
		StreamRequestBody:    o.StreamRequestBody,
		ReduceMemoryUsage:    o.ReduceMemoryUsage,
		TLSConfig:            o.TLSConfig,
	}
	return s, nil
}

// Handler returns the fully wrapped request handler, including middleware. It
// is exported for tests and for embedding the server in a custom listener.
func (s *Server) Handler() fasthttp.RequestHandler { return s.handler }

// Router exposes the underlying router for features this package does not
// wrap, such as file serving or a custom method table. Routes registered
// directly on it bypass the Endpoint adapter but still pass through
// Options.Middleware and the access log.
func (s *Server) Router() *router.Router { return s.router }

// Get registers a GET endpoint. The pattern must begin with "/"; an invalid
// registration panics at startup.
func (s *Server) Get(pattern string, fn Endpoint) {
	s.register(fasthttp.MethodGet, pattern, fn, nil)
}

// Post registers a POST endpoint. The pattern must begin with "/"; an invalid
// registration panics at startup.
func (s *Server) Post(pattern string, fn Endpoint) {
	s.register(fasthttp.MethodPost, pattern, fn, nil)
}

// Handle registers a raw fasthttp handler. It is the escape hatch for
// endpoints that need the underlying request context directly.
func (s *Server) Handle(method, pattern string, handler fasthttp.RequestHandler) {
	s.registerHandler(method, pattern, handler, nil)
}

func (s *Server) register(method, pattern string, fn Endpoint, mws []Middleware) {
	s.registerHandler(method, pattern, s.wrapEndpoint(fn, mws), nil)
}

func (s *Server) registerHandler(method, pattern string, handler fasthttp.RequestHandler, mws []Middleware) {
	s.assertRoute(method, pattern)
	s.router.Handle(method, pattern, applyMiddleware(mws, handler))
}

// assertRoute rejects programmer errors at registration time, before the
// server starts accepting requests.
func (s *Server) assertRoute(method, pattern string) {
	if method == "" {
		panic("apiserver: route method must not be empty")
	}
	validatePattern(pattern)
}

// Serve runs the server on ln until ctx is cancelled or serving fails. The
// listener is closed on return. Serve may be called once per Server.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	if ln == nil {
		return fmt.Errorf("%w: nil listener", ErrInvalidOptions)
	}
	if !s.started.CompareAndSwap(false, true) {
		return ErrServing
	}
	defer func() { _ = ln.Close() }()

	s.logger.Info("http server started", "addr", ln.Addr().String(), "protocol", s.opts.Protocol, "tls", s.opts.TLSConfig != nil)

	errCh := make(chan error, 1)
	go func() { errCh <- s.serve(ln) }()

	select {
	case err := <-errCh:
		return s.serveError(err)
	case <-ctx.Done():
	}

	s.logger.Info("http server draining")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.opts.ShutdownTimeout)
	shutdownErr := s.http.ShutdownWithContext(shutdownCtx)
	// If Shutdown happened before Serve registered the listener, it did not
	// close it. Closing the listener guarantees the accept loop stops.
	_ = ln.Close()

	select {
	case err := <-errCh:
		cancel()
		if shutdownErr != nil {
			return fmt.Errorf("apiserver: shutdown: %w", shutdownErr)
		}
		return s.serveError(err)
	case <-shutdownCtx.Done():
		cancel()
		if shutdownErr == nil {
			shutdownErr = shutdownCtx.Err()
		}
		return fmt.Errorf("apiserver: shutdown: %w", shutdownErr)
	}
}

func (s *Server) serve(ln net.Listener) error {
	if s.opts.Protocol == ProtocolHTTP2 {
		return serveHTTP2(s.http, ln)
	}
	if s.opts.TLSConfig != nil {
		return s.http.ServeTLS(ln, "", "")
	}
	return s.http.Serve(ln)
}

// serveError converts a fasthttp serve error into a package error, treating a
// closed listener as a clean stop.
func (s *Server) serveError(err error) error {
	switch {
	case err == nil, errors.Is(err, net.ErrClosed):
		s.logger.Info("http server stopped")
		return nil
	default:
		s.logger.Error("http server stopped", "error", err)
		return fmt.Errorf("%w: %w", ErrServe, err)
	}
}
