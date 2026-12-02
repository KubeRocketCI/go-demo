# go-demo

[![Apache License 2.0](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)

Minimal Go REST API service. Exposes one endpoint that returns a greeting.

## API

| Method | Path            | Response                          |
|--------|-----------------|-----------------------------------|
| GET    | `/api/v1/hello` | `{"message":"Hello, World!"}`     |
| GET    | `/healthz`      | `.` (liveness and readiness)      |

The OpenAPI spec is in `internal/api/oapi.yaml`. Server and model code is generated from it with `oapi-codegen`.

## Configuration

| Variable | Default | Description      |
|----------|---------|------------------|
| `PORT`   | `8080`  | HTTP listen port |

## Development

Prerequisites: Go 1.27+.

```sh
make generate   # regenerate internal/api/server_gen.go and internal/models/models_gen.go from oapi.yaml
make lint       # golangci-lint
make test       # lint, unit tests with coverage, CRAP gate; CRAP_CHECK=false skips the gate
make build      # binary in dist/api-<arch>
```

Run locally:

```sh
go run ./cmd/go-demo
curl http://localhost:8080/api/v1/hello
```

Edit `internal/api/oapi.yaml`, then run `make generate`. Do not edit `*_gen.go` files.

## Deployment

The Helm chart is in `deploy-templates`. The `Dockerfile` packages `dist/api-${TARGETARCH}` into a distroless image.

## License

[Apache License 2.0](LICENSE)
