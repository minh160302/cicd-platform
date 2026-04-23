# Base implementation

Each worker is run as a [Kubernetes Job](https://kubernetes.io/docs/concepts/workloads/controllers/job/)

## Install

You need to set GITHUB_TOKEN by running

```shell
source ./devops/k8s/v2/secret.sh
```

This command prompts users for the GitHub token, sets it as the shell variable, then create as a Kubernetes Secret.

Then, apply the K8s YAML files:

```shell
k apply -f devops/k8s/v2
```

## Development

For local development, `make run` still works as expected.
