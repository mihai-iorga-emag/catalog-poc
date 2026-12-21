---
id: "quality/changes"
category: "quality"
priority: 4
source_refs: ["Dockerfile", "Makefile", "README.md", "internal/catalog/pricing_test.go", "internal/httpapi/handlers.go", "internal/httpapi/handlers_test.go"]
depends_on: ["domain/rules", "operations/setup"]
fact_hash: "02eba2de58b2636f"
---

# Changing the service safely

Run `make check` (`go vet` plus `go test ./...`) before and after every change. Tests live in `internal/catalog/pricing_test.go` and `internal/httpapi/handlers_test.go`. The HTTP tests start the real router through `newTestServer`, using `catalog.SeedProducts()`. Many assertions depend on that seed data.

### Recipe 1: support a new currency

Say you add a currency such as `USD`. Touch these places in order:

1. `internal/catalog/pricing.go`: add a constant next to `RON`, `EUR` and `HUF`.
2. Same file: add an entry to `fxRates` (units of the currency per 1 RON).
3. Same file: add an entry to `fractionDigits`. `Convert` reads this map. If you forget it, the lookup returns zero and the amount rounds to whole units.
4. `internal/httpapi/handlers.go`, in `handlers.product`: update the message `currency must be one of RON, EUR, HUF`. It is a hard-coded string, so it does not follow the maps.

`ParseCurrency` accepts any code that is a key in `fxRates`, so you need no parser change.

Tests to extend:
- `TestConvert`: add a row.
- `TestParseCurrency`: add the code to the accepted cases. `USD` is currently in the rejected list in `TestParseCurrency` and in `TestProductErrors` (`/products/1?currency=USD`). If you add `USD`, change those cases to another unsupported code.
- `TestProduct`: add one request for the new currency.

### Recipe 2: change a request parameter or its limits

Example: change the `qty` range.

1. `internal/httpapi/handlers.go`: change `defaultQty` or `maxQty`. The `invalid_qty` message is built from `maxQty`, so it follows.
2. Update `TestProductErrors`. It hard-codes `qty=11` as the first value above the limit.
3. `TestProduct` relies on the default quantity of 1 ("defaults 1 and RON").

For a new parameter, parse and validate it in `handlers.product`. Add a new error code through `writeError`. Add the code to the `TestProductErrors` table. Check the order of the checks. The handler validates `id`, then `currency`, then `qty`, and only then looks up the product. That is why `/products/99?currency=USD` returns `invalid_currency` and not `product_not_found`. A new check placed after `Store.Get` changes that behaviour.

### Recipe 3: add a field to a product

1. `internal/catalog/product.go`: add the field to `Product`. Set it in `catalog.SeedProducts()`.
2. `internal/httpapi/responses.go`: add a JSON-tagged field to `ProductResponse`. Add it to `ProductSummary` if the index needs it.
3. `internal/httpapi/handlers.go`: fill it in `handlers.product` and, if needed, `handlers.index`.
4. Assert it in `TestIndex` or `TestProduct`.

Prices stay as `PriceMinor` in RON bani. Convert only when building the response, with `money`.

### What breaks easily

- `TestIndex` expects three products and indexes them by position (`Products[1]` is the book, `Products[2]` is the tee). `Store.List` orders by ID. Adding or reordering seed products breaks these tests.
- Money values in tests are exact floats. A change to `fxRates` or `fractionDigits` changes `TestConvert` and the HTTP expectations (for example `278074` HUF, `14.47` EUR).
- `Product.UnitPrice` uses integer division, so the discount rounds down (999 at 15% gives 849). Do not switch it to floats. The index shows the discounted price in RON.
- `ListPrice` is a pointer with `omitempty`. It is only set when `DiscountPercent > 0`. The test checks that it is omitted for undiscounted products.
- Error codes are part of the API: `invalid_id`, `invalid_currency`, `invalid_qty`, `product_not_found`, `internal`. Tests compare the code strings.
- `writeJSON` sends the status before encoding. An encoding error cannot change the response.
- `TestRouting` expects `/healthz` to return `{"status":"ok"}`, an unknown path to return 404 and `POST /` to return 405. Router changes must keep this.
- The Dockerfile copies only `go.mod`, `cmd` and `internal`. A new top-level source directory will not be in the image build.

### Troubleshooting

- A currency you added returns `invalid_currency`: check that it is in `fxRates`. Then check the code is uppercase in the constant.
- Amounts have the wrong decimals: check `fractionDigits`.
- The message lists the wrong currencies: the string in `handlers.product` was not updated.
- Unexpected `invalid_id` for `/products/0`: ids must be integers of at least 1.
- Tests fail on counts or positions: check the seed data.
- The port is busy on `make run`: use `PORT=9090 make run`.

## Related notes

- Read first: [Business rules](../domain/rules.md)
- Read first: [Configuration, testing and shipping](../operations/setup.md)
