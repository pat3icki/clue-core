package apiserver

import (
	"context"
	"errors"
	"net"

	"github.com/valyala/fasthttp"
)

var (
	// ErrInvalidOptions reports an Options value that cannot be served.
	ErrInvalidOptions = errors.New("apiserver: invalid options")
	// ErrServe reports an HTTP server that stopped with an error.
	ErrServe = errors.New("apiserver: serve")
	// ErrServing reports a Server that was already started.
	ErrServing = errors.New("apiserver: server already serving")

	// ErrNone is the explicit empty server error.
	ErrNone *Error = nil
)

// Error is an HTTP error whose status, code and message are safe to send to a
// client. The wrapped cause is logged but never serialized.
type Error struct {
	// Status is the HTTP status code. Zero means 500.
	Status int
	// Code is a stable machine-readable identifier such as "invalid_json".
	Code string
	// Message is a short message safe to expose to clients.
	Message string
	// Err is the wrapped cause. It is never sent to the client.
	Err error
}

// Error implements error.
func (e *Error) Error() string {
	code := e.Code
	if code == "" {
		code = "error"
	}
	switch {
	case e.Err == nil && e.Message == "":
		return "apiserver: " + code
	case e.Err == nil:
		return "apiserver: " + code + ": " + e.Message
	case e.Message == "":
		return "apiserver: " + code + ": " + e.Err.Error()
	default:
		return "apiserver: " + code + ": " + e.Message + ": " + e.Err.Error()
	}
}

// Unwrap returns the wrapped cause.
func (e *Error) Unwrap() error { return e.Err }

// WithCause returns a copy of e that carries cause for logging without
// exposing it to clients.
func (e *Error) WithCause(cause error) *Error {
	clone := *e
	clone.Err = cause
	return &clone
}

// ErrBadRequest returns a 400 error.
func ErrBadRequest(code, message string) *Error {
	return &Error{Status: fasthttp.StatusBadRequest, Code: code, Message: message}
}

// ErrUnauthorized returns a 401 error.
func ErrUnauthorized(code, message string) *Error {
	return &Error{Status: fasthttp.StatusUnauthorized, Code: code, Message: message}
}

// ErrForbidden returns a 403 error.
func ErrForbidden(code, message string) *Error {
	return &Error{Status: fasthttp.StatusForbidden, Code: code, Message: message}
}

// ErrNotFound returns a 404 error.
func ErrNotFound(code, message string) *Error {
	return &Error{Status: fasthttp.StatusNotFound, Code: code, Message: message}
}

// ErrMethodNotAllowed returns a 405 error.
func ErrMethodNotAllowed(code, message string) *Error {
	return &Error{Status: fasthttp.StatusMethodNotAllowed, Code: code, Message: message}
}

// ErrPayloadTooLarge returns a 413 error.
func ErrPayloadTooLarge(code, message string) *Error {
	return &Error{Status: fasthttp.StatusRequestEntityTooLarge, Code: code, Message: message}
}

// ErrUnsupportedMediaType returns a 415 error.
func ErrUnsupportedMediaType(code, message string) *Error {
	return &Error{Status: fasthttp.StatusUnsupportedMediaType, Code: code, Message: message}
}

// ErrTooManyRequests returns a 429 error.
func ErrTooManyRequests(code, message string) *Error {
	return &Error{Status: fasthttp.StatusTooManyRequests, Code: code, Message: message}
}

// ErrInternal returns a 500 error whose cause is logged but not exposed.
func ErrInternal(cause error) *Error {
	return &Error{
		Status:  fasthttp.StatusInternalServerError,
		Code:    "internal",
		Message: "internal error",
		Err:     cause,
	}
}

// errorEnvelope is the response body for every error.
type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

// writeError maps err and writes the error envelope.
func writeError(ctx *fasthttp.RequestCtx, err error, reqID string) {
	status, code, message := classify(err)
	writeErrorPayload(ctx, status, code, message, reqID)
}

// writeErrorPayload writes a fixed error envelope without inspecting the
// response state, so callers can preserve headers such as Allow.
func writeErrorPayload(ctx *fasthttp.RequestCtx, status int, code, message, reqID string) {
	ctx.Response.Header.Set("Cache-Control", "no-store")
	body := errorEnvelope{Error: errorBody{Code: code, Message: message, RequestID: reqID}}
	if err := writeJSON(ctx, status, body); err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.Response.Header.SetContentType("application/json")
		ctx.SetBodyString(`{"error":{"code":"internal","message":"internal error"}}`)
	}
}

// classify maps an error returned by an endpoint to status, code and message.
func classify(err error) (status int, code, message string) {
	var apiErr *Error
	if errors.As(err, &apiErr) {
		status = apiErr.Status
		if status == 0 {
			status = fasthttp.StatusInternalServerError
		}
		code, message = apiErr.Code, apiErr.Message
		if code == "" {
			code = defaultCode(status)
		}
		if message == "" {
			message = fasthttp.StatusMessage(status)
		}
		return status, code, message
	}

	var smallBuffer *fasthttp.ErrSmallBuffer
	var netErr net.Error
	switch {
	case errors.Is(err, fasthttp.ErrBodyTooLarge):
		return fasthttp.StatusRequestEntityTooLarge, "payload_too_large", "request body too large"
	case errors.As(err, &smallBuffer):
		return fasthttp.StatusRequestHeaderFieldsTooLarge, "headers_too_large", "request headers too large"
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &netErr) && netErr.Timeout():
		return fasthttp.StatusGatewayTimeout, "timeout", "request timed out"
	case errors.Is(err, context.Canceled):
		return statusClientClosedRequest, "canceled", "request cancelled"
	}

	return fasthttp.StatusInternalServerError, "internal", "internal error"
}

// parseStatus maps an error raised while fasthttp reads the request. These
// errors never reach an endpoint, so they are all client errors.
func parseStatus(err error) (status int, code, message string) {
	var smallBuffer *fasthttp.ErrSmallBuffer
	var netErr net.Error

	switch {
	case errors.Is(err, fasthttp.ErrBodyTooLarge):
		return fasthttp.StatusRequestEntityTooLarge, "payload_too_large", "request body too large"
	case errors.As(err, &smallBuffer):
		return fasthttp.StatusRequestHeaderFieldsTooLarge, "headers_too_large", "request headers too large"
	case errors.As(err, &netErr) && netErr.Timeout():
		return fasthttp.StatusRequestTimeout, "request_timeout", "request timed out"
	default:
		return fasthttp.StatusBadRequest, "invalid_request", "request could not be parsed"
	}
}

// statusClientClosedRequest is nginx's non-standard 499, used when the server
// cancels a request during shutdown.
const statusClientClosedRequest = 499

func defaultCode(status int) string {
	switch status {
	case fasthttp.StatusBadRequest:
		return "invalid_request"
	case fasthttp.StatusUnauthorized:
		return "unauthorized"
	case fasthttp.StatusForbidden:
		return "forbidden"
	case fasthttp.StatusNotFound:
		return "not_found"
	case fasthttp.StatusMethodNotAllowed:
		return "method_not_allowed"
	case fasthttp.StatusRequestTimeout:
		return "request_timeout"
	case fasthttp.StatusRequestEntityTooLarge:
		return "payload_too_large"
	case fasthttp.StatusUnsupportedMediaType:
		return "unsupported_media_type"
	case fasthttp.StatusTooManyRequests:
		return "too_many_requests"
	case fasthttp.StatusServiceUnavailable:
		return "unavailable"
	case fasthttp.StatusGatewayTimeout:
		return "timeout"
	default:
		return "error"
	}
}

// handleParseError implements fasthttp.Server.ErrorHandler. It runs before the
// middleware stack, so it creates its own request ID.
func (s *Server) handleParseError(ctx *fasthttp.RequestCtx, err error) {
	reqID := requestIDFrom(ctx)
	if reqID == "" {
		reqID = newRequestID()
	}
	s.logger.Warn("http request rejected",
		"error", err,
		"request_id", reqID,
		"remote", remoteIP(ctx),
	)
	status, code, message := parseStatus(err)
	ctx.Response.Reset()
	ctx.Response.Header.Set("X-Request-ID", reqID)
	writeErrorPayload(ctx, status, code, message, reqID)
}

// compile-time check that Error implements error.
var _ error = (*Error)(nil)
