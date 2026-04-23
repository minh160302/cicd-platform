# CLI

This module contains the code for the CLI layer of the CI/CD platform. It is a standalone project that is powered by [Cobra](https://cobra.dev/) and Makefile.

## Build tool

We use Make as the build tool for this project. The commands are in `cli/Makefile`

- `make build`: Build the Go project.
  - output binary to `~/go/bin/cicd` allows developers to run the CLI anywhere.
- `make test`: Run all tests
- `make run`: Run the application
- `make clean`: Clear the Go build cache
- `make lint`: Run golangci-lint to check for code issues
- `make fix`: Run linter with auto-fix enabled
- `make coverage`: Run tests with coverage and enforce minimum 80% threshold
- `make coverage-html`: Generate an HTML coverage report (`coverage.html`)
  - `open coverage.html`: Quickly open the coverage HTML file in browser
- `make install`: Build and install the binary to the Go bin path
- `make all`: Run CI check (clean, build, test, lint)

## CLI Development

To add new subcommand, please run:

```shell
cobra-cli add <subcommand>
```
