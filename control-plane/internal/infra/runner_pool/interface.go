package runner_pool

import (
	"cicd/control-plane/internal/models"
	"context"
)

type IRunnerPool interface {
	// Start begins the reaper goroutine
	Start(ctx context.Context) error

	// Acquire finds an idle container matching the key, or returns nil
	Acquire(jobID string) *Worker

	// Create makes a new container via the runner and registers it with the pool
	Create(ctx context.Context) (*Worker, error)

	// AcquireOrCreate tries to find an idle container, or creates a new one
	AcquireOrCreate(ctx context.Context, jobID string) (*Worker, error)

	// Run executes the container via the runner
	Run(workerID string, job models.Job, repository, branch, commit, pipelineName, stageName string) error

	// ReadLogs reads logs from the container
	ReadLogs(containerID string) error

	// Release returns a container to the pool or destroys it
	// reusable=true: return the worker back to the pool for later use (i.e success jobs, failed jobs but ignore-failure)
	// reusable=false: destroy the worker (i.e failed jobs)
	Release(ctx context.Context, workerID string, reusable bool) error

	// Stats returns current pool statistics
	Stats() PoolStats

	// Shutdown gracefully stops the pool and cleans up containers
	Shutdown(ctx context.Context) error
}
