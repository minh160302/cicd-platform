# control-plane

This folder contains the code of the control plane. As the brain of the CI/CD platform, the control plane offers the following logic:

- Arrange the execution order
- Orchestrate the workers

## Build tool

We use Make as the build tool for this project. The commands are in `control-plane/Makefile`

- `make build`: Build the Go project
- `make test`: Run all tests
- `make run`: Run the application
- `make clean`: Clear the Go build cache
- `make lint`: Run golangci-lint to check for code issues
- `make fix`: Run linter with auto-fix enabled
- `make coverage`: Run tests with coverage and enforce minimum 80% threshold
- `make coverage-html`: Generate an HTML coverage report (`coverage.html`)
  - `open coverage.html`: Quickly open the coverage HTML file in browser
- `make generate`: Generate Go code from the OpenAPI spec using oapi-codegen
- `make all`: Run CI check(clean, build, test, lint)

## API Development

If developers want to update the API definitions (i.e path, method, I/O specs, etc.), they must update the OpenAPI specs at `openapi.yml` first then run `make generate`. We use [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen) to reduce the boilerplate code for API development.

The `make generate` command updates the API interface in `internal/api/api.gen.go`. Then developers can update the implementation in `internal/api/api.go`.

## Metrics

Some of the key metrics the control plane offers:

- Build duration (p50, p90, p99)
- Total number of pipeline runs
- Build success/failure rate
- Resource comsumption

All metrics are created in `internal/metrics/metrics.go`
