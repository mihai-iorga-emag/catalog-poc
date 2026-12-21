---
id: "architecture/request-flow"
category: "architecture"
priority: 2
source_refs: ["cmd/server/main.go", "internal/httpapi/handlers.go", "internal/httpapi/router.go"]
depends_on: ["project/quick-start"]
fact_hash: "67fda3c79f4d6b9b"
---

# Structure and request flow

The service has three packages. Dependencies point one way: `cmd/server` imports `internal/httpapi` and `internal/catalog`, and `internal/httpapi` imports `internal/catalog`. `internal/catalog` imports only the standard library.

### Layers

- `cmd/server` owns process setup. `main` builds a JSON `slog` logger on stdout and calls `run`. `run` reads `PORT` through `envOr` (default `8080`), builds the store, builds the `http.Server`, and handles shutdown. If `run` returns an error, `main` logs `server stopped` and exits with status 1.
- `internal/catalog` owns the data and the money rules. It holds `Product`, `Store`, `SeedProducts`, `ParseCurrency`, `Convert`, the fixed `fxRates` and the `fractionDigits` per currency. It knows nothing about HTTP.
- `internal/httpapi` owns the HTTP side. It holds `NewRouter`, the `handlers` type, the two middlewares, and the response types and writers (`writeJSON`, `writeError`).

### One request, in order

1. `run` starts `srv.ListenAndServe()` in a goroutine. The server's handler is the value returned by `httpapi.NewRouter(store, logger)`. The server sets `ReadHeaderTimeout` (5 s), `ReadTimeout` (10 s), `WriteTimeout` (10 s) and `IdleTimeout` (60 s).
2. `logRequests` runs first. It records the start time and wraps the writer in a `statusRecorder`, whose status defaults to 200. After the inner handler returns, it logs one `request` line with `method`, `path`, `status` and `duration_ms`. It leaves out query strings and client IPs on purpose.
3. `recoverPanics` runs next. It defers a `recover`. On a panic it logs `panic` with the path, the value and the stack. Then it calls `writeError` with 500 and code `internal`. If the panic value is `http.ErrAbortHandler`, it re-panics and does not write a response.
4. The `http.ServeMux` matches the route. The routes are `GET /{$}`, `GET /products/{id}` and `GET /healthz`.
5. The handler runs. It is one of `handlers.index`, `handlers.product` or `handlers.healthz`.
6. The handler answers through `writeJSON`. `writeJSON` sets the content type, writes the status, then encodes the body. It ignores an encoding error, because the status line has already gone out.

The recovered request still gets a log line. The code does not show that its logged status is 500.

### What the router answers itself

Some requests never reach a handler, so the handlers do not shape the response. Observed responses:

- An unknown path gives 404 with `text/plain`.
- A trailing slash gives 404 with `text/plain`.
- A `HEAD` request gives 200 with `application/json`.
- An unsupported method gives 405 with `text/plain` and `Allow: GET, HEAD`.

These responses are not the JSON error shape from `writeError`. They still pass through `logRequests`, because it wraps the mux.

### Inside `handlers.product`

The handler validates in this order and returns on the first failure:

1. `id` must be an integer of at least 1, or it returns 400 `invalid_id`.
2. `currency` is optional and defaults to `RON`. `catalog.ParseCurrency` accepts `RON`, `EUR` and `HUF` in any letter case, or the handler returns 400 `invalid_currency`.
3. `qty` is optional. It defaults to `defaultQty` (1) and must be between 1 and `maxQty` (10), or the handler returns 400 `invalid_qty`.
4. `Store.Get` returns `catalog.ErrNotFound` for a missing product, which becomes 404 `product_not_found`. Any other error becomes 500 `internal`.

`index` lists products with prices in RON only. `product` computes `UnitPrice` and the total in bani, then converts both with `money`. When `DiscountPercent` is above 0, the response also carries `list_price` and `discount_percent`.

### Design decisions

- **Money as integers.** `Product.PriceMinor` is in RON bani. `UnitPrice` applies the discount with integer division, which rounds down. `Convert` runs only when a response is built. It rounds to the currency's display precision, which is 2 digits for `RON` and `EUR` and 0 for `HUF`.
- **State.** `Store` is read-only and in memory. `NewStore` clones and sorts the products by ID, and nothing changes them afterwards. It is therefore safe for concurrent use without locks. `List` returns a clone. `Get` is a linear scan. The data comes from `SeedProducts`, and the exchange rates are fixed.
- **Dependency injection.** There are no globals for the store or the logger. `main` creates the logger and passes it to `run`. `run` creates the store and passes both to `NewRouter`. `NewRouter` puts the store into `handlers` and gives the logger to the middlewares. Handlers get the store from their struct.
- **Concurrency and shutdown.** The server runs in a goroutine and reports its error on `errCh`. `run` waits on `errCh` and on a context from `signal.NotifyContext` for `os.Interrupt` and `SIGTERM`. On a signal, it logs `shutting down` and calls `srv.Shutdown` with a 10 s timeout.
- **Specs by category.** `Product.Specs` is typed `any`. It holds `LaptopSpecs`, `BookSpecs` or `ApparelSpecs`, depending on `Category`.

## Related notes

- Read first: [Quick start](../project/quick-start.md)
- Used by: [Business rules](../domain/rules.md)
- Used by: [Error model](../api/errors.md)
- Used by: [Most used symbols](../references/symbols.md)
