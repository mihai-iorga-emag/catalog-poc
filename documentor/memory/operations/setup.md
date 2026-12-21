---
id: "operations/setup"
category: "operations"
priority: 4
source_refs: ["Dockerfile", "Makefile", "README.md", "cmd/server/main.go", "go.mod"]
depends_on: ["project/quick-start"]
fact_hash: "bf9f7b3996624f40"
---

# Configuration, testing and shipping

### Environment variables

The service reads one variable, `PORT`. `cmd/server#run` calls `envOr("PORT", "8080")`. `envOr` returns the variable if it is set and not empty. Otherwise it returns the fallback `8080`. The server listens on `":" + PORT`.

Three layers set the value:

- In code, the default is `8080`.
- With `make run`, the Makefile declares `PORT ?= 8080` and runs `PORT=$(PORT) go run ./cmd/server`. Use `PORT=9090 make run` to override it.
- In the image, the Dockerfile sets `ENV PORT=8080` and `EXPOSE 8080`.

With `make docker-run`, the Makefile runs `docker run --rm -p $(PORT):8080 $(IMAGE)`. `PORT` here only sets the host port. The container still listens on `8080`, because the Makefile does not pass `PORT` into the container.

### Timeouts, logs and shutdown

`cmd/server#run` sets these `http.Server` timeouts:

| Setting | Value |
|---|---|
| `ReadHeaderTimeout` | 5 seconds |
| `ReadTimeout` | 10 seconds |
| `WriteTimeout` | 10 seconds |
| `IdleTimeout` | 60 seconds |

`cmd/server#main` creates a JSON logger with `slog.NewJSONHandler(os.Stdout, nil)`. It passes the logger to `run`, which hands it to `httpapi.NewRouter`. Logs go to standard output. `run` logs `listening` with the address. If `run` returns an error, `main` logs `server stopped` and exits with code 1.

Shutdown works like this:

1. `run` calls `signal.NotifyContext` for `os.Interrupt` and `SIGTERM`.
2. `ListenAndServe` runs in a goroutine and sends its result on `errCh`.
3. `run` waits on `errCh` and on the signal context.
4. On a signal, it logs `shutting down` and calls `srv.Shutdown` with a 10 second timeout.
5. If `ListenAndServe` fails first, `run` returns that error without a graceful shutdown.

### Test and quality commands

All of these are `make` targets.

| Command | What it runs |
|---|---|
| `make test` | `go test ./...` |
| `make vet` | `go vet ./...` |
| `make check` | `vet`, then `test` |

Test files are `internal/catalog/pricing_test.go` and `internal/httpapi/handlers_test.go`.

### Build and ship

- `make run` starts the server with `go run ./cmd/server`.
- `make build` runs `CGO_ENABLED=0 go build -trimpath -o bin/catalog ./cmd/server`.
- `make clean` removes `bin`.
- `make docker-build` runs `docker build -t catalog-poc:local .`.
- `make docker-run` runs the image, as described above.

The Dockerfile has two stages:

- The build stage uses `golang:1.26-alpine`. It copies `go.mod`, `cmd` and `internal`. It then runs `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/catalog ./cmd/server`.
- The final stage uses `gcr.io/distroless/static-debian12:nonroot`. It contains only the binary `/catalog`, plus `ENV PORT=8080` and `EXPOSE 8080`. It runs as `nonroot:nonroot` with `ENTRYPOINT ["/catalog"]`.

The image build adds `-ldflags="-s -w"`. `make build` does not.

### What is enforced

No pipeline is defined in the repository. There is no CI configuration. `make vet`, `make test`, `make check` and the build and Docker targets are commands you run yourself. Nothing enforces them.

## Related notes

- Read first: [Quick start](../project/quick-start.md)
- Used by: [Changing the service safely](../quality/changes.md)
