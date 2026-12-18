package apiserver

import (
	"strings"

	"github.com/valyala/fasthttp"
)

// Group registers routes under a shared path prefix and middleware stack.
// A Group is a registration helper, not a runtime object: it is valid only
// during setup.
type Group struct {
	s      *Server
	prefix string
	mws    []Middleware
}

// Group creates a group under prefix and calls fn to register its routes.
// The prefix must begin with "/". Nested groups concatenate their prefixes.
func (s *Server) Group(prefix string, fn func(g *Group)) {
	validatePattern(prefix)
	fn(&Group{s: s, prefix: prefix})
}

// Group creates a nested group. The child inherits the parent's middleware
// stack as it exists at the time of the call.
func (g *Group) Group(prefix string, fn func(g *Group)) {
	validatePattern(prefix)
	fn(&Group{
		s:      g.s,
		prefix: g.prefix + prefix,
		mws:    append([]Middleware(nil), g.mws...),
	})
}

// Use appends middleware to the group. It applies only to routes registered
// after the call, because middleware is composed at registration time.
func (g *Group) Use(mw ...Middleware) {
	g.mws = append(g.mws, mw...)
}

// Get registers a GET endpoint on the group.
func (g *Group) Get(pattern string, fn Endpoint) {
	g.s.register(fasthttp.MethodGet, g.prefix+pattern, fn, g.mws)
}

// Post registers a POST endpoint on the group.
func (g *Group) Post(pattern string, fn Endpoint) {
	g.s.register(fasthttp.MethodPost, g.prefix+pattern, fn, g.mws)
}

// Handle registers a raw fasthttp handler on the group, wrapped by the group
// middleware.
func (g *Group) Handle(method, pattern string, handler fasthttp.RequestHandler) {
	g.s.registerHandler(method, g.prefix+pattern, handler, g.mws)
}

// validatePattern rejects relative or empty route patterns. Registration is
// developer configuration, so a bad pattern panics at startup.
func validatePattern(pattern string) {
	if pattern == "" || !strings.HasPrefix(pattern, "/") {
		panic("apiserver: route pattern must begin with '/': " + pattern)
	}
}
