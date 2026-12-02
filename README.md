# go-demo

[![Apache License 2.0](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)

Minimal Go REST API service for KubeRocketCI demos. Serves `GET /api/v1/hello` → `{"message":"Hello, World!"}` and `/healthz` on `PORT` (default `8080`). Code is generated from `internal/api/oapi.yaml` (`make generate`); deploy with the Helm chart in `deploy-templates`.

```sh
make test                  # lint, tests, CRAP gate
go run ./cmd/go-demo
curl http://localhost:8080/api/v1/hello
```

## License

[Apache License 2.0](LICENSE)
