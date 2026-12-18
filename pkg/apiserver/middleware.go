package apiserver

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net"
	"runtime/debug"
	"strings"
	"time"

	"github.com/fasthttp/router"
	"github.com/valyala/fasthttp"
)

// Middleware wraps a fasthttp request handler. Middleware passed to Options
// runs for every routed request, including 404 and 405 responses.
type Middleware func(next fasthttp.RequestHandler) fasthttp.RequestHandler

// contextKey is the type of the keys this package stores in the fasthttp user
// value map, so it cannot collide with router parameters or caller values.
type contextKey string

const (
	requestIDKey contextKey = "apiserver.request_id"
	remoteIPKey  contextKey = "apiserver.remote_ip"
)

// applyMiddleware wraps handler with mws, outermost first.
func applyMiddleware(mws []Middleware, handler fasthttp.RequestHandler) fasthttp.RequestHandler {
	for i := len(mws) - 1; i >= 0; i-- {
		if mws[i] == nil {
			continue
		}
		handler = mws[i](handler)
	}
	return handler
}

// requestID assigns an identifier to every request, reusing a client value
// only when it is well formed.
func requestID(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		id := string(ctx.Request.Header.Peek("X-Request-ID"))
		if !validRequestID(id) {
			id = newRequestID()
		}
		ctx.SetUserValue(requestIDKey, id)
		ctx.Response.Header.Set("X-Request-ID", id)
		next(ctx)
	}
}

func requestIDFrom(ctx *fasthttp.RequestCtx) string {
	if v, ok := ctx.UserValue(requestIDKey).(string); ok {
		return v
	}
	return ""
}

func validRequestID(id string) bool {
	if len(id) < 8 || len(id) > 128 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case c == '.', c == '_', c == '-':
		default:
			return false
		}
	}
	return true
}

func newRequestID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		// crypto/rand does not fail in practice; a timestamp keeps the request
		// identifiable without panicking.
		return fmt.Sprintf("t%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf[:])
}

// realIP records the client address advertised by a trusted proxy. fasthttp
// does not parse forwarding headers itself.
func realIP(trust bool) Middleware {
	if !trust {
		return func(next fasthttp.RequestHandler) fasthttp.RequestHandler { return next }
	}
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			if ip := forwardedIP(ctx); ip != "" {
				ctx.SetUserValue(remoteIPKey, ip)
			}
			next(ctx)
		}
	}
}

// forwardedIP returns the nearest address in X-Forwarded-For, falling back to
// X-Real-IP. Invalid values are ignored.
func forwardedIP(ctx *fasthttp.RequestCtx) string {
	if xff := string(ctx.Request.Header.Peek("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		for i := len(parts) - 1; i >= 0; i-- {
			ip := strings.TrimSpace(parts[i])
			if net.ParseIP(ip) != nil {
				return ip
			}
		}
	}
	if xri := strings.TrimSpace(string(ctx.Request.Header.Peek("X-Real-IP"))); net.ParseIP(xri) != nil {
		return xri
	}
	return ""
}

func remoteIP(ctx *fasthttp.RequestCtx) string {
	if v, ok := ctx.UserValue(remoteIPKey).(string); ok && v != "" {
		return v
	}
	return ctx.RemoteIP().String()
}

// matchedRoute returns the route pattern that served the request, when known.
func matchedRoute(ctx *fasthttp.RequestCtx) string {
	if v, ok := ctx.UserValue(router.MatchedRoutePathParam).(string); ok {
		return v
	}
	return ""
}

// recoverer turns a panic into a logged 500 without killing the connection.
func recoverer(logger *slog.Logger) Middleware {
	return func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			defer func() {
				recovered := recover()
				if recovered == nil {
					return
				}
				id := requestIDFrom(ctx)
				if id == "" {
					id = newRequestID()
				}
				logger.Error("http panic",
					"panic", recovered,
					"stack", string(debug.Stack()),
					"request_id", id,
				)
				ctx.Response.Reset()
				ctx.Response.Header.Set("X-Request-ID", id)
				writeErrorPayload(ctx, fasthttp.StatusInternalServerError, "internal", "internal error", id)
			}()
			next(ctx)
		}
	}
}

// accessLog records one structured line per request.
func (s *Server) accessLog(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		start := time.Now()
		next(ctx)
		s.logger.Info("http request",
			"method", string(ctx.Method()),
			"path", string(ctx.Path()),
			"route", matchedRoute(ctx),
			"status", ctx.Response.StatusCode(),
			"bytes", len(ctx.Response.Body()),
			"duration", time.Since(start),
			"request_id", requestIDFrom(ctx),
			"remote", remoteIP(ctx),
		)
	}
}
