package run

import (
	"cicd/control-plane/internal/infra/runner_pool"
	"cicd/control-plane/internal/models"
	"context"
	"fmt"
	"sync"
)

var _ IRunService = (*RunV1Impl)(nil)

type RunV1Impl struct {
	RunnerPool runner_pool.IRunnerPool
	Ctx        context.Context
}

// Notes on v1 logic:
// - Same execution plan as v0
// - Maintain a pool of workers starting with zero container.
// If a job completes, its container is saved into the pool.
// The next jobs arrive and the pool decide whether there's already the same image created before.
// Then every X minutes, a background job will clean unused containers
// Minh Nguyen 02/01/2026
func (r *RunV1Impl) Run(executionOrder *models.ExecutionOrder, repository, branch, commit string, _ bool) error {
	if executionOrder == nil {
		return fmt.Errorf("unexpected error: execution order is null")
	}

	for _, stageOrder := range executionOrder.Stages {
		var wg sync.WaitGroup

		errs := make(chan error, len(stageOrder.Clusters))

		for _, cluster := range stageOrder.Clusters {
			wg.Add(1)

			go func(c [][]models.Job) {
				defer wg.Done()

				if err := r.runJobCluster(c, repository, branch, commit, executionOrder.Pipeline.Name, stageOrder.Name); err != nil {
					errs <- err
				}
			}(cluster)
		}

		wg.Wait()
		close(errs)

		err := aggregateErrors(errs, fmt.Sprintf("failed at stage %s", stageOrder.Name))
		if err != nil {
			return err
		}
	}

	return nil
}

// Cluster: [[j1], [j2, j4], [j3]]
func (r *RunV1Impl) runJobCluster(cluster [][]models.Job, repository, branch, commit, pipelineName, stageName string) error {
	for _, parallelJobs := range cluster {
		var wg sync.WaitGroup

		errs := make(chan error, len(parallelJobs))

		for _, job := range parallelJobs {
			wg.Add(1)

			go func(c models.Job) {
				defer wg.Done()

				err := r.runJob(c, repository, branch, commit, pipelineName, stageName)
				if err != nil {
					errs <- err
				}
			}(job)
		}

		wg.Wait()
		close(errs)

		err := aggregateErrors(errs, "failed processing job cluster")
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *RunV1Impl) runJob(job models.Job, repository, branch, commit, pipeline, stage string) error {
	var err error

	worker, err := r.RunnerPool.AcquireOrCreate(r.Ctx, job.Id)
	if err != nil {
		return err
	}

	err = r.RunnerPool.Run(worker.ID, job, repository, branch, commit, pipeline, stage)

	// If job fails, return an error. Only proceed with
	// r.RunnerPool.Release if we want to ignore failed executions
	if err != nil {
		_ = r.RunnerPool.Release(r.Ctx, worker.ID, false)
		return err
	}

	return r.RunnerPool.Release(r.Ctx, worker.ID, true)
}
