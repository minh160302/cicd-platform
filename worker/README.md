# Worker

This folder contains the code of the CI/CD Worker that runs a CI/CD job. The `control-plane` runs each job in one container of the `worker`'s Docker image.

## Build tools

We use Make as the build tool for this project. The commands are in `worker/Makefile`

- `make build`: Build the Go project
- `make test`: Run all tests
- `make run`: Run the application
- `make clean`: Clear the Go build cache
- `make lint`: Run golangci-lint to check for code issues
- `make fix`: Run linter with auto-fix enabled
- `make coverage`: Run tests with coverage and enforce minimum 80% threshold
- `make coverage-html`: Generate an HTML coverage report (`coverage.html`)
  - `open coverage.html`: Quickly open the coverage HTML file in browser
- `make all`: Run the CI check (clean, build, test, lint)

## Development

The file `.env.example` is provided for you to create your own `.env` file.

To test the worker on local, run `make build` first. After a binary `worker` is compiled, you can run the worker as the following example:

```bash
❯ ./worker '{
    "repository": "github.com/CS7580-SEA-2025/cli-minh160302",
    "branch": "main",
    "commit": "latest",
    "configuration": {
        "pipeline": "CI",
        "stage": "ci",
        "job": {
            "name": "compile",
            "image": "golang:1.24.5",
            "script": [
                "echo \"Compile project\"",
                "make build"
            ]
        }
    }
}'
2026/01/21 18:35:43 Start initializing worker...
2026/01/21 18:35:43 Payload: {Repository:github.com/CS7580-SEA-2025/cli-minh160302 Branch:main Commit:latest Configuration:{Pipeline:CI Stage:ci Job:{Name:compile Image:golang:1.24.5 Script:[echo "Compile project" make build]}}}
2026/01/21 18:35:43 Cloning https://github.com/CS7580-SEA-2025/cli-minh160302.git to /var/folders/cw/6gkw3_r17kjdfs1n3_flc0700000gp/T/repo-clone-1763640278...
Enumerating objects: 97, done.
Counting objects: 100% (97/97), done.
Compressing objects: 100% (72/72), done.
Total 97 (delta 20), reused 83 (delta 13), pack-reused 0 (from 0)
2026/01/21 18:35:52 Pulling golang:1.24.5...
2026/01/21 18:36:11 Container created: CI.ci.compile (d1a53ecd31ea)
2026/01/21 18:36:18 --- Output ---
Compile project
go build ./cmd/calctl
/go: downloading github.com/spf13/cobra v1.10.1
/go: downloading github.com/spf13/pflag v1.0.10
```

Please check `worker/payload/example.json` for the sample payload.

## Docker

Build the image

```bash
docker built -t worker .
```

Run the worker container

```bash
docker run --env-file .env worker '{"repository":"github.com/CS7580-SEA-SP26/ts-team","branch":"main","commit":"latest","configuration":{"pipeline":"example1","stage":"s1","job":{"name":"j1","image":"golang:1.25.6-alpine","script":["echo j1"]}}}'
```

Tag and push the image

```bash
docker tag worker <account>/cicd-worker && docker push <account>/cicd-worker
```
