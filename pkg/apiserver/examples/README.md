# apiserver examples

Runnable programs for [`pkg/apiserver`](../). Each directory is a `main`
package except [`testing`](testing), which is a test-only package. Run one with:

```sh
go run ./pkg/apiserver/examples/<name>
```

| Example | Port | Demonstrates |
| --- | --- | --- |
| [`basic`](basic) | 8081 | Smallest useful server: one route, defaults, graceful shutdown. |
| [`tour`](tour) | 8080 | Groups, strict JSON decoding, typed errors, raw handlers, readiness. |
| [`middleware`](middleware) | 8082 | Global vs group middleware, order, user values, 404 coverage. |
| [`errors`](errors) | 8083 | Error constructors, custom statuses, domain-error mapping, hidden causes, 204. |
| [`health`](health) | 8084 | Readiness checks, 503 while a dependency is down, liveness staying 200. |
| [`serve`](serve) | random | `Serve` with a caller-owned listener, for embedding or TLS. |
| [`testing`](testing) | none | Calling `Handler()` directly in tests: no sockets, no ports. |

All examples bind `127.0.0.1`; stop them with Ctrl-C.

## Suggested order

1. [`basic`](basic) - create a server and register one route.
2. [`tour`](tour) - the full feature walkthrough with copy-paste curl commands.
3. [`middleware`](middleware) and [`errors`](errors) - cross-cutting behavior.
4. [`health`](health) and [`serve`](serve) - operations and embedding.
5. [`testing`](testing) - test the same stack without a network.

## Conventions shared by the examples

- The listen address and read timeout are always set; every other option has a
  usable default.
- Signals live in `main`, not in the package. `Run` returns after a graceful
  drain, so the process exits with status 0.
- Handlers return `(value, error)`. A non-nil value becomes `200` JSON, `nil`
  becomes `204`, and `*apiserver.Error` controls a failure response.
- Health probes (`/healthz`, `/readyz`) are optional middleware from
  `pkg/apiserver/health`, installed like any other `Options.Middleware`.
