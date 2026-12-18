package apiserver

import (
	"testing"

	"github.com/valyala/fasthttp"
)

func TestGroupPrefixAndParams(t *testing.T) {
	srv := newTestServer(t, nil)
	srv.Group("/v1/codes", func(g *Group) {
		g.Get("/{code}", func(c *Context) (Response, *Error) {
			b := Bytes{ContentType: ContentTypeJSON}
			_ = b.Encode(map[string]string{"code": c.Param("code")})
			return Response{Bytes: b}, ErrNone
		})
		g.Group("/{code}/history", func(g *Group) {
			g.Get("/", func(c *Context) (Response, *Error) {
				b := Bytes{ContentType: ContentTypeJSON}
				_ = b.Encode(map[string]string{"code": c.Param("code")})
				return Response{Bytes: b}, ErrNone
			})
		})
	})

	ctx := do(srv, fasthttp.MethodGet, "/v1/codes/42", nil)
	wantStatus(t, ctx, fasthttp.StatusOK)
	if body := decodeBody[map[string]string](t, ctx); body["code"] != "42" {
		t.Fatalf("code param = %q", body["code"])
	}

	ctx = do(srv, fasthttp.MethodGet, "/v1/codes/7/history/", nil)
	wantStatus(t, ctx, fasthttp.StatusOK)
	if body := decodeBody[map[string]string](t, ctx); body["code"] != "7" {
		t.Fatalf("nested code param = %q", body["code"])
	}
}

func TestGroupMiddleware(t *testing.T) {
	mark := func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			ctx.Response.Header.Set("X-Mark", "1")
			next(ctx)
		}
	}

	srv := newTestServer(t, nil)
	srv.Group("/g", func(g *Group) {
		g.Get("/before", func(c *Context) (Response, *Error) { return Response{}, ErrNone })
		g.Use(mark)
		g.Get("/after", func(c *Context) (Response, *Error) { return Response{}, ErrNone })
		g.Group("/sub", func(g *Group) {
			g.Get("/nested", func(c *Context) (Response, *Error) { return Response{}, ErrNone })
		})
	})
	srv.Get("/outside", func(c *Context) (Response, *Error) { return Response{}, ErrNone })

	if got := string(do(srv, fasthttp.MethodGet, "/g/before", nil).Response.Header.Peek("X-Mark")); got != "" {
		t.Fatalf("middleware ran before Use: X-Mark = %q", got)
	}
	if got := string(do(srv, fasthttp.MethodGet, "/g/after", nil).Response.Header.Peek("X-Mark")); got != "1" {
		t.Fatalf("group middleware missing: X-Mark = %q", got)
	}
	if got := string(do(srv, fasthttp.MethodGet, "/g/sub/nested", nil).Response.Header.Peek("X-Mark")); got != "1" {
		t.Fatalf("nested group did not inherit middleware: X-Mark = %q", got)
	}
	if got := string(do(srv, fasthttp.MethodGet, "/outside", nil).Response.Header.Peek("X-Mark")); got != "" {
		t.Fatalf("group middleware leaked outside the group: X-Mark = %q", got)
	}
}

func TestGroupPost(t *testing.T) {
	srv := newTestServer(t, nil)
	srv.Group("/v1", func(g *Group) {
		g.Post("/items", func(c *Context) (Response, *Error) {
			b := Bytes{ContentType: ContentTypeJSON}
			_ = b.Encode(map[string]string{"created": "1"})
			return Response{Bytes: b}, ErrNone
		})
	})

	ctx := do(srv, fasthttp.MethodPost, "/v1/items", nil)
	wantStatus(t, ctx, fasthttp.StatusOK)
	if body := decodeBody[map[string]string](t, ctx); body["created"] != "1" {
		t.Fatalf("body = %+v", body)
	}
}

func TestGroupHandleRaw(t *testing.T) {
	mark := func(next fasthttp.RequestHandler) fasthttp.RequestHandler {
		return func(ctx *fasthttp.RequestCtx) {
			ctx.Response.Header.Set("X-Mark", "1")
			next(ctx)
		}
	}

	srv := newTestServer(t, nil)
	srv.Group("/raw", func(g *Group) {
		g.Use(mark)
		g.Handle(fasthttp.MethodPut, "/item", func(ctx *fasthttp.RequestCtx) {
			ctx.SetStatusCode(fasthttp.StatusAccepted)
			ctx.SetBodyString("raw")
		})
	})

	ctx := do(srv, fasthttp.MethodPut, "/raw/item", nil)
	wantStatus(t, ctx, fasthttp.StatusAccepted)
	if got := string(ctx.Response.Body()); got != "raw" {
		t.Fatalf("body = %q, want raw", got)
	}
	if got := string(ctx.Response.Header.Peek("X-Mark")); got != "1" {
		t.Fatalf("group middleware missing on raw handler: X-Mark = %q", got)
	}
}

func TestServerHandleRaw(t *testing.T) {
	srv := newTestServer(t, nil)
	srv.Handle(fasthttp.MethodPatch, "/raw", func(ctx *fasthttp.RequestCtx) {
		ctx.SetStatusCode(fasthttp.StatusNoContent)
	})

	ctx := do(srv, fasthttp.MethodPatch, "/raw", nil)
	wantStatus(t, ctx, fasthttp.StatusNoContent)
}

func TestServerRouter(t *testing.T) {
	srv := newTestServer(t, nil)
	srv.Router().GET("/direct", func(ctx *fasthttp.RequestCtx) {
		ctx.SetBodyString("direct")
	})

	ctx := do(srv, fasthttp.MethodGet, "/direct", nil)
	wantStatus(t, ctx, fasthttp.StatusOK)
	if got := string(ctx.Response.Body()); got != "direct" {
		t.Fatalf("body = %q, want direct", got)
	}
}

func TestGroupPathValidation(t *testing.T) {
	srv := newTestServer(t, nil)
	for _, pattern := range []string{"", "relative"} {
		pattern := pattern
		t.Run(pattern, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("Group(%q) did not panic", pattern)
				}
			}()
			srv.Group(pattern, func(g *Group) {})
		})
	}
}
