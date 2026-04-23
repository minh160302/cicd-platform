package run

import (
	"cicd/control-plane/internal/infra/runner"
	"cicd/control-plane/internal/models"
	"fmt"
	"sync"
)

var _ IRunService = (*RunV0Impl)(nil)

type RunV0Impl struct {
	Runner runner.IRunner
}

// Notes on v0 logic:
// - Stage runs in sequence
// - In each stage, jobs are grouped into clusters using Union-Find algorithm
// - Clusters run in parallel
// - In each cluster, jobs are run in sequence
// Minh Nguyen 01/17/2026
func (r *RunV0Impl) Run(executionOrder *models.ExecutionOrder, repository, branch, commit string, _ bool) error {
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
func (r *RunV0Impl) runJobCluster(cluster [][]models.Job, repository, branch, commit, pipelineName, stageName string) error {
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

func (r *RunV0Impl) runJob(job models.Job, repository, branch, commit, pipeline, stage string) error {
	var err error

	workerId, err := r.Runner.Create()
	if err != nil {
		return err
	}

	err = r.Runner.Run(workerId, job, repository, branch, commit, pipeline, stage)
	if err != nil {
		return err
	}

	return r.Runner.Delete(workerId)
}
