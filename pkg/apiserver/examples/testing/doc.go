// Package example shows how to test an apiserver server in-process.
//
// Calling Handler directly exercises the full stack - request ID, middleware,
// router, Endpoint adapter, error mapping - without binding a port, so tests
// stay fast and do not collide.
package example
