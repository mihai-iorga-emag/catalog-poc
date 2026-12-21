---
id: "api/errors"
category: "api"
priority: 3
source_refs: ["internal/httpapi/handlers.go", "internal/httpapi/middleware.go", "internal/httpapi/responses.go", "internal/httpapi/router.go"]
depends_on: ["architecture/request-flow"]
fact_hash: "16be1e1214e9ac5d"
---

# Error model

Errors reach the client from three places: a handler, the panic-recovery middleware, and the Go `net/http` router. Only the first two use the JSON error body.

### Body shape

Every application error has the same body, defined by `ErrorResponse` and `ErrorBody` in `internal/httpapi/responses.go`:

```json
{"error": {"code": "invalid_id", "message": "id must be a positive integer"}}
```

`code` is a stable machine-readable string. `message` is text for people. Handlers and middleware build the body only through `writeError`. It calls `writeJSON`, which sets `Content-Type: application/json; charset=utf-8`, sends the status line, then encodes the body. If encoding fails after that, the error is dropped, because the status is already sent.

### Validation order in `GET /products/{id}`

`handlers.product` checks its inputs in a fixed order and returns on the first failure. So only one error is reported, and the earlier check wins:

1. `id` must parse as an integer and be at least 1. Otherwise `400 invalid_id`.
2. `currency`, if present and not empty, must be accepted by `catalog.ParseCurrency`. Otherwise `400 invalid_currency`. `ParseCurrency` trims spaces and ignores letter case, and it accepts `RON`, `EUR` and `HUF`. A value of only spaces (`%20`) is not an empty string, so it fails.
3. `qty`, if present and not empty, must be an integer from 1 to `maxQty` (10). Otherwise `400 invalid_qty`. The default is `defaultQty` (1).
4. The store lookup. `catalog.ErrNotFound` becomes `404 product_not_found`.

For example, a bad `id` together with a bad `currency` returns `invalid_id`. A missing product with a bad `qty` returns `invalid_qty`, not `product_not_found`, because the lookup runs last.

Any other error from `Store.Get` becomes `500 internal`. `Store.Get` currently returns only `ErrNotFound`, so that branch is a safeguard.

`GET /` and `GET /healthz` have no inputs and no error paths of their own.

### Router and framework errors

The router is a `http.ServeMux` built in `NewRouter`. It answers some requests itself, before any handler runs. These responses do not use the JSON error body:

- Unknown path: `404`, `text/plain`.
- Trailing slash, for example on `/products/1/`: `404`, `text/plain`. `GET /{$}` matches only the root.
- Unsupported method: `405`, `text/plain`, with `Allow: GET, HEAD`.

`HEAD` requests are served by the `GET` routes and return `200` with `application/json`.

A client must therefore not assume that every error parses as JSON. Check the status and the `Content-Type` first. `error.code` exists only on handler and middleware errors.

### Unexpected failures

`NewRouter` wraps the mux as `logRequests(logger, recoverPanics(logger, mux))`. If a handler panics, `recoverPanics` logs the path, the panic value and the stack at error level. It then calls `writeError` with `500 internal` and the message `internal server error`. The client gets the same body as the `500` from `product`, and no panic detail.

One panic is not handled. `http.ErrAbortHandler` is re-panicked so that `net/http` can abort the connection as it normally does.

`recoverPanics` writes a new response, so it assumes the handler had not yet written one. If the handler already sent its headers, the extra `500` cannot change the status the client received.

`logRequests` is the outer layer. It logs one line per request with method, path, status and duration. A recovered panic is logged too, because `logRequests` wraps the recovery layer. Query strings are not logged.

## Related notes

- Read first: [Structure and request flow](../architecture/request-flow.md)
- Used by: [Endpoints](endpoints.md)
