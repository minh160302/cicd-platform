# CI/CD Platform

A CI/CD platform built using multiple approaches to compare different distributed system patterns.

The platform consists of the following modules:

- `cli`: Command-line interface built with Cobra
- `control-plane`: API server for the CI/CD control plane
- `worker`: Worker image that executes individual job
- `docs`: Related design documentations
- `devops`: DevOps-related modules
  - `devops/local`: Local development instructions
  - `devops/k8s`: Kubernetes development

Please navigate to the corresponding folder for detailed instructions.

Approches we have implemeneted so far:

- `v0` (container base implementation): Each job runs in a completely new worker. The workers are Docker containers.
- `v1`: Maintain an in-memory worker pool. When a new job arrives, if there are no available worker in the pool, create a new worker for it. If so, reuse the worker. On completion, the worker comes back to the pool.
- `v2` (Kubernetes base implementation): Each job runs [Kubernetes Job](https://kubernetes.io/docs/concepts/workloads/controllers/job/). The K8s Job creates a pod with the worker image to run the CI/CD job.

## Github Token

Since the multi-project pipelines require us to clone Github repositories in-memory, you need to export Github token to environment variable. This token will be used by the CLI.

```shell
export GITHUB_TOKEN=...
```

To run the control plane, please navigate to the `devops` folder for instructions to run local and Kubernetes.
