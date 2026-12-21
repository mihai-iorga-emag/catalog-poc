---
id: "project/quick-start"
category: "project"
priority: 1
source_refs: ["Dockerfile", "Makefile", "README.md", "cmd/server/main.go", "go.mod", "internal/httpapi/router.go"]
depends_on: []
fact_hash: "1bf0ebcad723dd69"
---

# Quick start

`catalog-poc` is a small product catalog HTTP service written in Go with only the standard library. It serves a read-only list of seeded products as JSON. It also prices a product in `RON`, `EUR` or `HUF` for a chosen quantity. Its clients are developers and other services that need catalog data.

### Prerequisites

- Go. `go.mod` declares `go 1.22`. The `Dockerfile` builds with the `golang:1.26-alpine` image.
- `make`.
- `curl`, to send the first request.
- Docker, only if you want the container route.

### Setup

Run these from the repository root:

```sh
make check
make run
```

`make check` runs `go vet ./...` and then `go test ./...`. `make run` starts the server on port `8080`. To use another port, run `PORT=9090 make run`. The server logs JSON lines to stdout. One of them is `listening`.

In a second terminal, send the first request:

```sh
curl localhost:8080/
```

It returns `200` with `application/json`. The body has `count` set to `3` and a `products` array. Each entry has `id`, `slug`, `name`, `category`, `price`, `in_stock` and `url`. The first product is `nimbus-14-laptop` at `3499.99` `RON`, with `url` set to `/products/1`.

### Next requests

- `curl localhost:8080/healthz` returns `{"status":"ok"}`.
- `curl "localhost:8080/products/2?currency=EUR&qty=2"` returns the product with prices in `EUR`. `qty` must be between 1 and 10.

### Docker

```sh
make docker-build docker-run
```

This builds the image `catalog-poc:local` and runs it with `PORT` mapped to container port `8080`. Then `curl localhost:8080/` works the same way.

## Related notes

- Used by: [Structure and request flow](../architecture/request-flow.md)
- Used by: [Configuration, testing and shipping](../operations/setup.md)
