# Comparison v0 versus v1 run API

We compare the execution performance between the `/v1/run` API approach and the base implementation (`/v0/run` API).

## API Design

- `POST /v0/run`: Each job is run in a separate container (worker). The scripts of each job are run with the Docker-in-Docker technique within the worker.
- `POST /v1/run`: Each job is run in a separate container (worker). On completion, workers will be saved in a worker pool for reuse.

As an abstraction of a production CI/CD platform,

- the `/v0/run` API is the design in which jobs are executed in non-reusable VMs,
- while the `/v1/run` API is where each job is executed in a VM that can be reused by other jobs.

## Test pipeline

Make sure you have the Control Plane running at `localhost:8080`.

The pipeline configuration we used for this comparison has the following execution plan:

```bash
❯ cicd dryrun playground/compare_v0_v1/example.yaml

╔════════════════════════════════════════╗
║  Pipeline: example2                    ║
╚════════════════════════════════════════╝

Stage: s1
j1 → [j2, j3] → [j4, j5] → j6
│
j7 → j8
```

## Results

The v0 Run API benchmark result shows an average of 41.6 seconds per pipeline run.

```
❯ ./benchmark.sh v0
Benchmarking v0: cicd run --file ../../.pipelines/compare_v0_v1/v0.yaml
Running 10 times...

Run  1:    32.38 s  ✓
Run  2:    32.61 s  ✓
Run  3:    34.01 s  ✓
Run  4:    37.32 s  ✓
Run  5:    40.95 s  ✓
Run  6:    43.58 s  ✓
Run  7:    44.12 s  ✓
Run  8:    46.48 s  ✓
Run  9:    52.30 s  ✓
Run 10:    52.70 s  ✓

========================================
RESULTS (v0)
========================================
Total runs:        10
Successful:        10
Failed:            0

Run Times (seconds):
  Average:         41.645
  Min:             32.379
  Max:             52.700
  Median:          42.267
  Total:           416.457
```

The v1 Run API benchmark result outperform the v0 API with an average of 24.1 seconds per run.

```
❯ ./benchmark.sh v1
Benchmarking v1: cicd run --file ../../.pipelines/compare_v0_v1/v1.yaml
Running 10 times...

Run  1:    29.69 s  ✓
Run  2:    23.27 s  ✓
Run  3:    24.59 s  ✓
Run  4:    24.09 s  ✓
Run  5:    23.74 s  ✓
Run  6:    23.48 s  ✓
Run  7:    23.16 s  ✓
Run  8:    23.61 s  ✓
Run  9:    23.14 s  ✓
Run 10:    23.08 s  ✓

========================================
RESULTS (v1)
========================================
Total runs:        10
Successful:        10
Failed:            0

Run Times (seconds):
  Average:         24.185
  Min:             23.082
  Max:             29.685
  Median:          23.547
  Total:           241.855
```

Metrics visualization:

![metrics](metrics.png)

## Analysis

When running the same pipeline 10 consecutive times, the `/v1/run` API shows clear performance improvements. This confirms that worker containers are being reused as intended, which also explains why `v1`'s first run is significantly slower than its subsequent executions.

The `/v0/run` API is noticeably slower than v1. Interestingly, its performance degrades further in subsequent executions, likely due to compute resource constraints on the local machine.

While the `/v1/run` API implementation is not yet fully correct and optimized, these results demonstrate that reusing computing resources significantly reduces CI/CD execution latency.

## Summary

In a production CI/CD platform, the `/v1/run` API is the preferred approach for the following reasons:

- It maximizes the reuse of computing resources
- It offers configurable parameters for different use cases (e.g., reaping intervals, number of workers)

However, due to its implementation complexity, we prefer the `/v0/run` approach for local development.

## Future Work

Below are some ideas to improve the `/v1/run` API approach:

- Improve some concurrency issues
- Pre-populate the worker pool with historical data
