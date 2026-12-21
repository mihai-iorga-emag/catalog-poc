<!-- documentor:begin -->
## Project documentation for agents

- Guide: [documentor/DOCUMENTATION.md](documentor/DOCUMENTATION.md). Read the section you need, not the whole file.
- API contract: [documentor/swagger/swagger.json](documentor/swagger/swagger.json), source: swag v1.16.6 from the annotations in the Go code. Never edit it by hand.
- Task notes: start at [documentor/memory/index.md](documentor/memory/index.md) and follow only relevant links.
- Code graph: [documentor/graphify/README.md](documentor/graphify/README.md). Use it to find callers before changing a symbol.
- API client: [documentor/postman/README.md](documentor/postman/README.md).
- Commands: `make run`, `make check`, `make test`, `make build`.

Rules that are easy to break:
- Prices are integers in RON bani: `internal/catalog#Product`
- Discount rounds down: `internal/catalog#Product.UnitPrice`
- Total is computed in bani, then converted: `internal/httpapi#handlers.product`
- Conversion rounding: `internal/catalog#Convert`

After a code change run documentor again. The notes are stale when `source_digest` in [documentor/manifest.json](documentor/manifest.json) no longer matches; the API annotations above the handlers belong to the generator.
<!-- documentor:end -->
