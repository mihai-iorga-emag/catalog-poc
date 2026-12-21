---
id: "domain/rules"
category: "domain"
priority: 3
source_refs: ["internal/catalog/pricing.go", "internal/catalog/product.go", "internal/httpapi/handlers.go"]
depends_on: ["architecture/request-flow"]
fact_hash: "7ea215358ed32123"
---

# Business rules

All money is stored and computed in RON minor units (bani) as `int64`. The code converts to another currency only when it builds a response. For `GET /products/{id}`, `handlers.product` works in this order:

1. It parses `id`, then `currency` (default `RON`), then `qty` (default `defaultQty` = `1`, at most `maxQty` = `10`). The first invalid value returns a `400`.
2. It loads the product with `Store.Get`. A missing product returns `404 product_not_found`.
3. `Product.UnitPrice` applies the discount in bani: `PriceMinor * (100 - DiscountPercent) / 100`. Go integer division rounds the result down.
4. The total is `unit * qty`, still in bani.
5. `money` calls `Convert` separately for the unit price, the total and (for discounted products) the list price. `Convert` divides by 100, multiplies by the rate in `fxRates`, and rounds half away from zero to `fractionDigits`: 2 digits for `RON` and `EUR`, 0 digits for `HUF`.

### Why the total is not unit price × qty

Because the total is converted from bani, it can differ from the displayed unit price times `qty`. `GET /products/1?currency=EUR&qty=3` returns `unit_price` `704.2` and `total` `2112.59`. Multiplying the displayed unit price by three does not give `2112.59`, so that shortcut is wrong. The service converts the bani total (`10499.97` RON, as in `GET /products/1?currency=RON&qty=3`) with the `EUR` rate `0.2012` and rounds only that one result. Clients should show the `total` field and not recompute it.

### Stock

The service never changes stock. `Store` is read-only after construction. `index` reports `in_stock` as `Stock > 0`. `product` reports `available` as `Stock >= qty`, so the same product can be in stock but not available for a larger `qty`.

### Rules

<!-- claims:rules -->
- **Prices are integers in RON bani.** `PriceMinor` holds the list price in RON bani. Discounts and totals are computed on these integers before any conversion. ([`Product`](../../../internal/catalog/product.go#L15))
- **Discount rounds down.** The unit price is `PriceMinor * (100-DiscountPercent) / 100` using integer division, so it rounds down. With `DiscountPercent <= 0` the list price is used unchanged. ([`Product.UnitPrice`](../../../internal/catalog/product.go#L30))
- **Total is computed in bani, then converted.** The total is the unit price in bani times `qty`. It is converted to the currency once, not built from the rounded unit price. ([`handlers.product`](../../../internal/httpapi/handlers.go#L68))
- **Conversion rounding.** `Convert` rounds half away from zero (`math.Round`) to each currency's display precision. ([`Convert`](../../../internal/catalog/pricing.go#L43))
- **Fixed exchange rates.** Rates are fixed, in units of the currency per 1 RON: `RON` 1, `EUR` 0.2012, `HUF` 79.45. ([`fxRates`](../../../internal/catalog/pricing.go#L19))
- **Display precision.** `RON` and `EUR` use 2 fraction digits. `HUF` uses 0. ([`fractionDigits`](../../../internal/catalog/pricing.go#L26))
- **Currency parsing.** The currency code is trimmed and upper-cased, and it must be a key of `fxRates`. Otherwise the handler returns `400 invalid_currency`. Without the parameter the currency is `RON`. ([`ParseCurrency`](../../../internal/catalog/pricing.go#L33))
- **Quantity limits.** `qty` defaults to `1` and must be an integer from 1 to `maxQty` (`10`). Otherwise the handler returns `400 invalid_qty`. ([`handlers.product`](../../../internal/httpapi/handlers.go#L68))
- **Product id must be positive.** A non-integer `id` or an `id` below 1 returns `400 invalid_id`. ([`handlers.product`](../../../internal/httpapi/handlers.go#L68))
- **Unknown product.** If `Store.Get` returns `ErrNotFound`, the response is `404 product_not_found`. ([`handlers.product`](../../../internal/httpapi/handlers.go#L68))
- **Availability depends on quantity.** `available` is true when stock covers the requested quantity. ([`handlers.product`](../../../internal/httpapi/handlers.go#L68))
- **In stock in the index.** The index marks a product `in_stock` when its stock is above zero. It always shows the discounted unit price in `RON`. ([`handlers.index`](../../../internal/httpapi/handlers.go#L33))
- **List price only for discounted products.** `list_price` and `discount_percent` appear only when `DiscountPercent > 0`. ([`handlers.product`](../../../internal/httpapi/handlers.go#L68))
<!-- /claims -->

## Related notes

- Read first: [Structure and request flow](../architecture/request-flow.md)
- Used by: [Changing the service safely](../quality/changes.md)
