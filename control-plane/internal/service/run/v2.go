package run

import (
	"cicd/control-plane/internal/infra/cache"
	"cicd/control-plane/internal/infra/runner"
	"cicd/control-plane/internal/models"
	"context"
	"fmt"
	"log/slog"
	"sync"
)

var _ IRunService = (*RunV2Impl)(nil)

type RunV2Impl struct {
	Ctx    context.Context
	Runner runner.IRunner
	Cache  cache.ICache
}

// Run implements [IRunService].
func (r *RunV2Impl) Run(executionOrder *models.ExecutionOrder, repository string, branch string, commit string, useCache bool) error {
	if executionOrder == nil {
		return fmt.Errorf("unexpected error: execution order is null")
	}

	// 0. If useCache=false, delete existing entry of the current pipeline in Redis, which includes execKey AND pipelineKey
	if !useCache {
		if err := r.clearCache(repository, branch, commit, executionOrder.Pipeline.Name); err != nil {
			return err
		}
	}

	// 1. Update the pipeline pointer to the latest commit
	if err := r.updateLatestCommitEntry(r.Ctx, repository, branch, commit, executionOrder.Pipeline.Name); err != nil {
		return err
	}

	// 2. Atomic claim
	result, err := cache.ClaimPipeline(r.Ctx, r.Cache, repository, commit, executionOrder.Pipeline.Name)
	if err != nil {
		return err
	}

	switch result {
	case cache.ClaimResultClaimed:
		status, err := r.executePipelineThenPublish(executionOrder, repository, branch, commit)
		slog.Debug(fmt.Sprintf("ClaimResultClaimed run status: %s", status))

		return err

	case cache.ClaimResultAttach:
		status, err := r.waitForResult(repository, commit, executionOrder.Pipeline.Name)
		slog.Debug(fmt.Sprintf("ClaimResultAttach run status: %s", status))

		switch status {
		case cache.PipelineChannelUnknown:
			return err
		case cache.PipelineChannelFailed:
			return fmt.Errorf("failed execution on the attached pipeline: %v", err)
		}

		return err

	case cache.ClaimResultCached:
		status, err := r.getCachedResult(repository, commit, executionOrder.Pipeline.Name)
		slog.Debug(fmt.Sprintf("ClaimResultCached run status: %s", status))

		return err

	default:
		return fmt.Errorf("unexpected claim result: %s", result)
	}
}

func (r *RunV2Impl) executePipelineThenPublish(executionOrder *models.ExecutionOrder, repository string, branch string, commit string) (string, error) {
	execKey := cache.GenerateExecKey(repository, commit, executionOrder.Pipeline.Name)
	doneCh := cache.GenerateDoneChannel(repository, commit, executionOrder.Pipeline.Name)

	// Check if this commit is still the latest for the branch.
	latest, err := r.Cache.Get(r.Ctx, cache.GeneratePipelineKey(repository, branch, executionOrder.Pipeline.Name))
	if err != nil {
		return cache.PipelineChannelUnknown, fmt.Errorf("executePipelineThenPublish check latest: %w", err)
	}

	if latest != commit {
		// Superseded by a newer commit
		_ = r.Cache.Set(r.Ctx, execKey, cache.PipelineChannelCancelled, 0)
		_ = r.Cache.Publish(r.Ctx, doneCh, cache.PipelineChannelCancelled)

		return cache.PipelineChannelCancelled, fmt.Errorf("pipeline is cancelled because the current SHA %s is not the latest commit", commit)
	} else {
		// Execute pipeline in worker
		// On execution error, publish a message as "failed...<execution error message>" to the channel
		err := r.executePipeline(executionOrder, repository, branch, commit)
		if err != nil {
			_ = r.Cache.Set(r.Ctx, execKey, cache.PipelineChannelFailed, 0)
			_ = r.Cache.Publish(r.Ctx, doneCh, fmt.Sprintf("%s+++%s", cache.PipelineChannelFailed, err.Error()))

			return cache.PipelineChannelFailed, fmt.Errorf("executePipelineThenPublish error: %w", err)
		}

		// Success --> Mark done
		_ = r.Cache.Set(r.Ctx, execKey, cache.PipelineChannelSuccess, 0)
		_ = r.Cache.Publish(r.Ctx, doneCh, cache.PipelineChannelSuccess)

		return cache.PipelineChannelSuccess, nil
	}
}

func (r *RunV2Impl) executePipeline(executionOrder *models.ExecutionOrder, repository string, branch string, commit string) error {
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

// Subscribe to a channel and wait until content is published to it.
// Finally, return
// - PipelineChannelSuccess on successful executions
// - PipelineChannelFailed on failed executions
// - PipelineChannelCancelled if the pipeline run is cancelled
// - PipelineChannelUnknown if unexpected error occurs
func (r *RunV2Impl) waitForResult(repository, commit, pipeline string) (string, error) {
	doneCh := cache.GenerateDoneChannel(repository, commit, pipeline)
	execKey := cache.GenerateExecKey(repository, commit, pipeline)

	type subResult struct {
		msg string
		err error
	}

	ch := make(chan subResult, 1)

	// Start subscribing in a goroutine so we're listening
	// before the re-check. If the executor publishes between
	// the Lua claim and now, the subscription catches it.
	go func() {
		msg, err := r.Cache.Subscribe(r.Ctx, doneCh)
		ch <- subResult{msg, err}
	}()

	// Re-check: if the executor already finished, no need to wait.
	status, err := r.Cache.Get(r.Ctx, execKey)
	if err != nil {
		return cache.PipelineChannelUnknown, fmt.Errorf("recheck exec key: %w", err)
	}

	if status != cache.PipelineChannelPending {
		return status, nil
	}

	// Still pending — wait for the Pub/Sub message.
	slog.Debug("pending...")

	res := <-ch
	if res.err != nil && res.msg == "" {
		return cache.PipelineChannelUnknown, fmt.Errorf("subscribe: %w", res.err)
	}

	return res.msg, res.err
}

func (r *RunV2Impl) getCachedResult(repository, commit, pipeline string) (string, error) {
	status, err := r.Cache.Get(r.Ctx, cache.GenerateExecKey(repository, commit, pipeline))
	if err != nil {
		return "", fmt.Errorf("get cached result: %w", err)
	}

	return status, nil
}

func (r *RunV2Impl) runJobCluster(cluster [][]models.Job, repository, branch, commit, pipelineName, stageName string) error {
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

func (r *RunV2Impl) runJob(job models.Job, repository, branch, commit, pipeline, stage string) error {
	var err error

	workerId, err := r.Runner.Create()
	if err != nil {
		return err
	}

	err = r.Runner.Run(workerId, job, repository, branch, commit, pipeline, stage)
	if err != nil {
		return err
	}

	// For debugging purpose, we don't clean up jobs after completion
	// return r.Runner.Delete(workerId)
	return nil
}

func (r *RunV2Impl) updateLatestCommitEntry(ctx context.Context, repository, branch, commit, pipeline string) error {
	cacheKey := cache.GeneratePipelineKey(repository, branch, pipeline)
	cacheValue := commit

	err := r.Cache.Set(ctx, cacheKey, cacheValue, 0)
	if err != nil {
		return fmt.Errorf("failed to updateLatestCommitEntry: %v", err)
	}

	return nil
}

// TODO: Clean MinIO storage entry
func (r *RunV2Impl) clearCache(repository, branch, commit, pipeline string) error {
	pipelineKey := cache.GeneratePipelineKey(repository, branch, pipeline)
	execKey := cache.GenerateExecKey(repository, commit, pipeline)
	err := r.Cache.Del(r.Ctx, pipelineKey, execKey)

	return err
}
