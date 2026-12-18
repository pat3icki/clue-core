# Tour

A runnable tour of `pkg/apiserver`. The program in [`main.go`](main.go) starts a
self-contained server with a tiny in-memory "codes" API.

[Back to the examples index](../README.md)

## Run

```sh
go run ./pkg/apiserver/examples/tour
```

The server listens on `127.0.0.1:8080` and shuts down gracefully on Ctrl-C.

## Try it

```sh
# Liveness: the process is up.
curl -i localhost:8080/healthz

# Readiness: every registered check passed.
curl -i localhost:8080/readyz

# 200 with a JSON array.
curl -i localhost:8080/v1/codes

# 200 with the path parameter.
curl -i localhost:8080/v1/codes/42

# 404 with the same error envelope as every other failure.
curl -i localhost:8080/v1/codes/7

# 200. The body is decoded strictly.
curl -i -X POST localhost:8080/v1/codes \
  -H 'Content-Type: application/json' -d '{"name":"demo"}'

# 400 invalid_json: unknown fields are rejected.
curl -i -X POST localhost:8080/v1/codes \
  -H 'Content-Type: application/json' -d '{"unknown":1}'

# 415 unsupported_media_type.
curl -i -X POST localhost:8080/v1/codes \
  -H 'Content-Type: text/plain' -d '{"name":"demo"}'

# 405 method_not_allowed, with an Allow header.
curl -i -X DELETE localhost:8080/v1/codes

# A raw fasthttp handler, still wrapped by the group middleware.
curl -i localhost:8080/v1/admin/stats
```

Routed responses carry `X-Request-ID`, including 404 and 405 responses. The ID is
also included in the JSON error envelope as `error.request_id`. The health probes
are optional middleware from `pkg/apiserver/health`, wired in with the same request
ID and logging stack. Errors look like:

```json
{"error":{"code":"code_not_found","message":"code does not exist","request_id":"..."}}
```

## What it demonstrates

| Feature | Where |
| --- | --- |
| Required options and defaults | `apiserver.New` in `run` |
| Liveness and readiness probes | `health.New` + `probes.Middleware()`, `AddReadinessCheck` |
| Route groups and path parameters | `srv.Group("/v1", ...)`, `c.Param` |
| Group middleware and ordering | `g.Use(requestLogger(...))` |
| Strict JSON decoding | `createCode` / `c.DecodeJSON` |
| Typed HTTP errors | `apiserver.NotFound`, `apiserver.BadRequest` |
| Raw fasthttp escape hatch | `g.Handle` on `/v1/admin/stats` |
| Graceful shutdown | `signal.NotifyContext` + `srv.Run(ctx)` |

## Things to notice

- Health probes are optional middleware from `pkg/apiserver/health`. They run in
  the normal middleware chain and answer requests on their paths before the router.
- Because the probe middleware handles `/healthz` and `/readyz` first, a route
  registered on either path is reachable only when the prober is not installed.
- Readiness returns `503` as soon as checks are registered and one fails. With no
  checks it returns `200`.
- An `Endpoint` that returns `(nil, nil)` produces `204 No Content`; a non-nil value
  is encoded as JSON with status `200`.
- `c.Context()` is the fasthttp request context. It is cancelled on server shutdown,
  not when the client disconnects, so outbound calls need their own timeout.
