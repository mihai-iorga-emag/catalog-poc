package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"catalog/internal/catalog"
)

const (
	defaultQty = 1
	maxQty     = 10
)

type handlers struct {
	store *catalog.Store
}

func money(bani int64, c catalog.Currency) Money {
	return Money{Amount: catalog.Convert(bani, c), Currency: string(c)}
}

// index returns the list of all catalog products
//
//	@Summary		Returns the list of all catalog products
//	@Description	Returns a count and a summary of every product in the catalog, ordered by ID. Each price is the unit price after discount, computed in RON bani with integer division that rounds down. It is then converted to RON, divided by 100 and rounded half away from zero to 2 decimals. in_stock is true when stock is above 0.
//	@Tags			products
//	@Produce		json
//	@Success		200	{object}	httpapi.IndexResponse	"Always returned with the JSON list of products. An empty catalog gives count 0 and an empty products array."
//	@Router			/ [get]
func (h *handlers) index(w http.ResponseWriter, _ *http.Request) {
	products := h.store.List()
	resp := IndexResponse{
		Count:    len(products),
		Products: make([]ProductSummary, 0, len(products)),
	}
	for _, p := range products {
		resp.Products = append(resp.Products, ProductSummary{
			ID:       p.ID,
			Slug:     p.Slug,
			Name:     p.Name,
			Category: string(p.Category),
			Price:    money(p.UnitPrice(), catalog.RON),
			InStock:  p.Stock > 0,
			URL:      fmt.Sprintf("/products/%d", p.ID),
		})
	}
	writeJSON(w, http.StatusOK, resp)
}

// product returns one product with prices converted for a quantity
//
//	@Summary		Returns one product with prices converted for a quantity
//	@Description	Returns the catalog product with its unit price, total for the requested quantity, stock and availability (stock >= qty). Prices are kept in RON bani; the unit price is the list price minus the discount, rounded down by integer division. The total is computed in bani as unit price times qty, and only then converted. Each amount is converted separately by Convert with fixed rates and rounded half away from zero, to 2 decimals for RON and EUR and to 0 for HUF. When the product is discounted, the converted list price and discount percent are also included.
//	@Tags			products
//	@Produce		json
//	@Param			id	path	int	true	"Product ID. If it is not an integer or is below 1, the handler returns 400 invalid_id."	minimum(1)
//	@Param			currency	query	string	false	"Currency for all returned amounts. Letter case does not matter and surrounding whitespace is trimmed. An empty value means RON. Any other value returns 400 invalid_currency."	Enums(RON, EUR, HUF)	default(RON)
//	@Param			qty	query	int	false	"Quantity used for the total and the availability check. An empty value means 1. A non-integer or out-of-range value returns 400 invalid_qty."	minimum(1)	maximum(10)	default(1)
//	@Success		200	{object}	httpapi.ProductResponse{specs=object}	"Product found. The body is a ProductResponse."
//	@Failure		400	{object}	httpapi.ErrorResponse	"Invalid id, unsupported currency, or qty that is not an integer from 1 to 10. Error codes: invalid_id, invalid_currency, invalid_qty."
//	@Failure		404	{object}	httpapi.ErrorResponse	"No product in the store has this id. Error codes: product_not_found."
//	@Failure		500	{object}	httpapi.ErrorResponse	"The store returned an error other than ErrNotFound. Error codes: internal."
//	@x-variants-specs	{"catalog.ApparelSpecs": ["sizes", "color", "material"], "catalog.BookSpecs": ["author", "pages", "isbn", "language", "format"], "catalog.LaptopSpecs": ["brand", "cpu", "ram_gb", "storage_gb", "screen_inches", "warranty_months"]}
//	@Router			/products/{id} [get]
func (h *handlers) product(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid_id", "id must be a positive integer")
		return
	}

	query := r.URL.Query()

	currency := catalog.RON
	if raw := query.Get("currency"); raw != "" {
		if currency, err = catalog.ParseCurrency(raw); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_currency", "currency must be one of RON, EUR, HUF")
			return
		}
	}

	qty := defaultQty
	if raw := query.Get("qty"); raw != "" {
		if qty, err = strconv.Atoi(raw); err != nil || qty < 1 || qty > maxQty {
			writeError(w, http.StatusBadRequest, "invalid_qty", fmt.Sprintf("qty must be an integer between 1 and %d", maxQty))
			return
		}
	}

	p, err := h.store.Get(id)
	if errors.Is(err, catalog.ErrNotFound) {
		writeError(w, http.StatusNotFound, "product_not_found", fmt.Sprintf("product %d does not exist", id))
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal server error")
		return
	}

	unit := p.UnitPrice()
	resp := ProductResponse{
		ID:          p.ID,
		Slug:        p.Slug,
		Name:        p.Name,
		Description: p.Description,
		Category:    string(p.Category),
		UnitPrice:   money(unit, currency),
		Quantity:    qty,
		Total:       money(unit*int64(qty), currency),
		Stock:       p.Stock,
		Available:   p.Stock >= qty,
		Rating:      p.Rating,
		Specs:       p.Specs,
	}
	if p.DiscountPercent > 0 {
		list := money(p.PriceMinor, currency)
		resp.ListPrice = &list
		resp.DiscountPercent = p.DiscountPercent
	}
	writeJSON(w, http.StatusOK, resp)
}

// healthz returns a static health status
//
//	@Summary		Returns a static health status
//	@Description	Returns HTTP 200 with a JSON body {"status":"ok"}. The handler reads no request input and does not touch the catalog store. No calculation, conversion or rounding happens. The response has Content-Type application/json; charset=utf-8.
//	@Tags			health
//	@Produce		json
//	@Success		200	{object}	httpapi.HealthResponse	"Always returned when the handler runs. The body is a HealthResponse with status set to 'ok'."
//	@Router			/healthz [get]
func (h *handlers) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, HealthResponse{Status: "ok"})
}
