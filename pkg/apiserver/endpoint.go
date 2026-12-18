package apiserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/valyala/fasthttp"
)

// Endpoint handles one HTTP request. A zero/empty Response produces 204 No
// Content. A returned *Error controls the status, code and client message.
type Endpoint func(c *Context) (Response, *Error)

// Response is the HTTP response returned by an Endpoint.
type Response struct {
	// Bytes is the response payload.
	Bytes Bytes
	// Status is the HTTP status code. Zero means 200, or 204 when the response is empty.
	Status int
	// Header contains response headers.
	Header http.Header
}

// JSON encodes v as a JSON response.
func JSON(v any) (Response, *Error) {
	b := Bytes{ContentType: ContentTypeJSON}
	if err := b.Encode(v); err != nil {
		return Response{}, ErrInternal(err)
	}
	return Response{Bytes: b}, ErrNone
}

// WithStatus returns a copy of the response with the given status code.
func (r Response) WithStatus(status int) Response {
	r.Status = status
	return r
}

// SetHeader returns a copy of the response with a header value set.
func (r Response) SetHeader(key, value string) Response {
	if r.Header == nil {
		r.Header = make(http.Header)
	}
	r.Header.Set(key, value)
	return r
}

// AddHeader returns a copy of the response with a header value added.
func (r Response) AddHeader(key, value string) Response {
	if r.Header == nil {
		r.Header = make(http.Header)
	}
	r.Header.Add(key, value)
	return r
}

// IsEmpty reports whether the response is the zero value.
func (r Response) IsEmpty() bool {
	return r.Status == 0 && len(r.Header) == 0 && r.Bytes.IsEmpty()
}

// Context is the per-request context passed to an Endpoint. It embeds the
// fasthttp request context, so headers, parameters and the raw body stay
// reachable.
type Context struct {
	*fasthttp.RequestCtx
	reqID       string
	maxBody     int
	contentType ContentType
	strict      []ContentType
}

// Context returns the request as a context.Context. fasthttp ties Done and
// Deadline to server shutdown, so callers that make network calls must apply
// their own timeout with context.WithTimeout.
func (c *Context) Context() context.Context { return c.RequestCtx }

// RequestID returns the request identifier assigned by the middleware.
func (c *Context) RequestID() string { return c.reqID }

// Param returns the path parameter named key, or "" when absent.
func (c *Context) Param(key string) string {
	if v, ok := c.UserValue(key).(string); ok {
		return v
	}
	return ""
}

// Bytes returns the request body as a content-type-aware payload. It enforces
// the configured max body size and strict content type allowlist.
func (c *Context) Bytes() (Bytes, *Error) {
	body := append([]byte(nil), c.PostBody()...)
	if c.maxBody > 0 && len(body) > c.maxBody {
		return Bytes{}, ErrPayloadTooLarge("payload_too_large", "request body too large")
	}

	rawCT := string(c.Request.Header.Peek("Content-Type"))
	ct := ParseContentType(rawCT)
	if len(c.strict) > 0 {
		if rawCT == "" {
			return Bytes{}, ErrUnsupportedMediaType("unsupported_media_type", "content type is required")
		}
		if ct == "" {
			return Bytes{}, ErrUnsupportedMediaType("unsupported_media_type", "content type is invalid")
		}
		if !contentTypeAllowed(ct, c.strict) {
			return Bytes{}, ErrUnsupportedMediaType("unsupported_media_type", "content type is not allowed")
		}
	}
	if ct == "" {
		if len(body) > 0 {
			ct = DetectContentType(body)
		}
		if ct == "" {
			ct = c.contentType
		}
	}
	return Bytes{ContentType: ct, Data: body}, ErrNone
}

// wrapEndpoint adapts an Endpoint to a fasthttp handler, applying group or
// route middleware around it.
func (s *Server) wrapEndpoint(fn Endpoint, mws []Middleware) fasthttp.RequestHandler {
	handler := func(ctx *fasthttp.RequestCtx) {
		c := &Context{
			RequestCtx:  ctx,
			reqID:       requestIDFrom(ctx),
			maxBody:     s.opts.MaxRequestBodySize,
			contentType: s.contentType,
			strict:      s.strictContentTypes,
		}
		resp, err := fn(c)
		if err != nil {
			writeError(ctx, err, c.reqID)
			return
		}
		if resp.IsEmpty() {
			ctx.SetStatusCode(fasthttp.StatusNoContent)
			return
		}
		for k, values := range resp.Header {
			for _, v := range values {
				ctx.Response.Header.Add(k, v)
			}
		}

		status := resp.Status
		if status == 0 {
			status = fasthttp.StatusOK
		}

		ct := normalizeContentType(resp.Bytes.ContentType)
		if ct == "" {
			ct = normalizeContentType(s.contentType)
		}
		switch ct {
		case "", ContentTypeJSON:
			if err := writeJSONBytes(ctx, status, resp.Bytes.Data); err != nil {
				s.logger.Error("encode response", "error", err, "request_id", c.reqID)
				writeError(ctx, ErrInternal(err), c.reqID)
			}
			return
		default:
			ctx.SetStatusCode(status)
			ctx.Response.Header.SetContentType(string(ct))
			ctx.SetBody(resp.Bytes.Data)
		}
	}
	return applyMiddleware(mws, handler)
}

// writeJSON writes v as a single JSON value with a trailing newline. It
// marshals before touching the response, so a failure leaves the response
// untouched.
func writeJSON(ctx *fasthttp.RequestCtx, status int, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("apiserver: encode response: %w", err)
	}
	return writeJSONBytes(ctx, status, append(body, '\n'))
}

func writeJSONBytes(ctx *fasthttp.RequestCtx, status int, body []byte) error {
	if len(body) == 0 {
		return fmt.Errorf("apiserver: encode response: empty json body")
	}
	if !json.Valid(bytes.TrimSpace(body)) {
		return fmt.Errorf("apiserver: encode response: invalid json")
	}
	ctx.SetStatusCode(status)
	ctx.Response.Header.SetContentType("application/json")
	ctx.SetBody(body)
	return nil
}
