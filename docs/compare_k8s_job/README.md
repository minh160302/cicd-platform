# Comparison v2 versus v3 run API

We compare the execution performance between the `/v2/run` API approach and the base implementation (`/v3/run` API).

## API Design

- `POST /v2/run`: Each CI/CD job runs in a separate Kubernetes Job, which summons a Pod to execute the scripts.
- `POST /v3/run`: Each cluster of CI/CD jobs runs in a Kubernetes Job (cluster is set of CI/CD jobs that can run in parallel).

The `v2` is the naive implementation of using Kubernetes Job as a separate CI/CD computation unit, while the `v3` applies the [Coarse Parallel Processing using a Worker Queue](https://kubernetes.io/docs/tasks/job/coarse-parallel-processing-work-queue/) that adds optimzation to the parallel job execution.

## Results

Run the test pipeline 30 times and below are the results of the two run APIs.

```
========================================
RESULTS (v2)
========================================
Total runs:        30
Successful:        30
Failed:            0

Run Times (seconds):
  Average:         21.173
  Min:             20.648
  Max:             22.814
  Median:          21.118
  Total:           635.215
```

```
========================================
RESULTS (v3)
========================================
Total runs:        30
Successful:        30
Failed:            0

Run Times (seconds):
  Average:         22.742
  Min:             20.864
  Max:             27.684
  Median:          22.200
  Total:           682.275
```

## Visualization

![metrics](./metrics.png)

