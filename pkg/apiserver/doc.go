// Package apiserver is the HTTP transport shared by Clue binaries.
//
// It is built on fasthttp and fasthttp/router and standardises the parts every
// service would otherwise repeat: content-type-aware payloads, a uniform error
// envelope, request IDs, request size limits, panic recovery, access logging,
// middleware, and graceful shutdown.
//
// The package is transport only. It knows nothing about Clue, chains, NATS or
// the authenticator.
//
// # Health probes
//
// Probes are optional and live in pkg/apiserver/health. Build a prober, pass its
// Middleware to Options, and register checks there. The core package reserves
// no paths and treats probe requests like any other middleware-handled request.
//
// # Trade-offs
//
// fasthttp is not net/http. The differences that matter here are:
//
//   - A handler receives a *fasthttp.RequestCtx. net/http handlers need an
//     adapter such as fasthttpadaptor.
//   - The default protocol is HTTP/2 (github.com/fasthttp/http2); HTTP/1.1 can
//     be selected with Options.Protocol.
//   - RequestCtx implements context.Context, but Done and Deadline are tied to
//     server shutdown, not to the client connection. Network calls made from a
//     handler must set their own timeout with context.WithTimeout.
//
// # Example
//
// A runnable example is in pkg/apiserver/examples/tour:
//
//	srv, err := apiserver.New(nil)
//	if err != nil {
//		return err
//	}
//	srv.Group("/v1/auth", func(g *apiserver.Group) {
//		g.Post("/challenge", challenge)
//		g.Post("/response", response)
//	})
//	ln, err := net.Listen("tcp", ":8080")
//	if err != nil {
//		return err
//	}
//	return srv.Serve(ctx, ln)
package apiserver
