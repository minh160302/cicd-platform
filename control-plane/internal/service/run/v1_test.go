package run

import (
	"cicd/control-plane/internal/infra/runner_pool"
	"cicd/control-plane/internal/models"
	"context"
	"errors"
	"sync"
	"testing"
)

func TestRunV1_NilExecutionOrder(t *testing.T) {
	mock := runner_pool.NewMockRunnerPool()
	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	err := r.Run(nil, "repo", "branch", "commit", false)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRunV1_EmptyStages(t *testing.T) {
	mock := runner_pool.NewMockRunnerPool()
	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	err := r.Run(&models.ExecutionOrder{Stages: []models.StageExecutionOrder{}}, "repo", "branch", "commit", false)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRunV1_SingleStage_SingleCluster_SingleJob(t *testing.T) {
	mock := runner_pool.NewMockRunnerPool()
	mock.AcquireOrCreateReturn = &runner_pool.Worker{ID: "worker-1"}

	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages: []models.StageExecutionOrder{
			{Name: "build", Clusters: [][][]models.Job{{{models.Job{Name: "job1"}}}}},
		},
	}

	err := r.Run(order, "repo", "main", "abc123", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.AcquireOrCreateCalls) != 1 {
		t.Errorf("AcquireOrCreate called %d times, want 1", len(mock.AcquireOrCreateCalls))
	}

	if len(mock.RunCalls) != 1 {
		t.Errorf("Run called %d times, want 1", len(mock.RunCalls))
	}

	if len(mock.ReleaseCalls) != 1 {
		t.Errorf("Release called %d times, want 1", len(mock.ReleaseCalls))
	}
}

func TestRunV1_SingleCluster_LevelsRunSequentially(t *testing.T) {
	mock := runner_pool.NewMockRunnerPool()
	mock.AcquireOrCreateReturn = &runner_pool.Worker{ID: "worker"}

	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	execOrder := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages: []models.StageExecutionOrder{
			{
				Name: "build",
				Clusters: [][][]models.Job{{
					{{Name: "j1"}},
					{{Name: "j2"}},
					{{Name: "j3"}},
				}},
			},
		},
	}

	err := r.Run(execOrder, "repo", "main", "abc", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.RunCalls) != 3 {
		t.Fatalf("Run called %d times, want 3", len(mock.RunCalls))
	}

	want := []string{"j1", "j2", "j3"}
	for i, name := range want {
		if mock.RunCalls[i].Job.Name != name {
			t.Errorf("RunCalls[%d].Job.Name = %q, want %q", i, mock.RunCalls[i].Job.Name, name)
		}
	}
}

func TestRunV1_ParallelJobsWithinLevel(t *testing.T) {
	mock := runner_pool.NewMockRunnerPool()
	mock.AcquireOrCreateReturn = &runner_pool.Worker{ID: "worker"}

	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages: []models.StageExecutionOrder{
			{
				Name: "test",
				Clusters: [][][]models.Job{{
					{{Name: "j1"}},
					{{Name: "j2"}, {Name: "j3"}, {Name: "j4"}},
					{{Name: "j5"}},
				}},
			},
		},
	}

	err := r.Run(order, "repo", "main", "abc", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.AcquireOrCreateCalls) != 5 {
		t.Errorf("AcquireOrCreate called %d times, want 5", len(mock.AcquireOrCreateCalls))
	}
}

func TestRunV1_MultipleClusters_RunInParallel(t *testing.T) {
	mock := runner_pool.NewMockRunnerPool()
	mock.AcquireOrCreateReturn = &runner_pool.Worker{ID: "worker"}

	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages: []models.StageExecutionOrder{
			{
				Name: "test",
				Clusters: [][][]models.Job{
					{{{Name: "c1j1"}}, {{Name: "c1j2"}}},
					{{{Name: "c2j1"}}},
					{{{Name: "c3j1"}}, {{Name: "c3j2"}}, {{Name: "c3j3"}}},
				},
			},
		},
	}

	err := r.Run(order, "repo", "main", "abc", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.AcquireOrCreateCalls) != 6 {
		t.Errorf("AcquireOrCreate called %d times, want 6", len(mock.AcquireOrCreateCalls))
	}
}

func TestRunV1_MultipleStages_RunSequentially(t *testing.T) {
	mock := runner_pool.NewMockRunnerPool()
	mock.AcquireOrCreateReturn = &runner_pool.Worker{ID: "worker"}

	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages: []models.StageExecutionOrder{
			{Name: "stage1", Clusters: [][][]models.Job{{{{Name: "j1"}}}}},
			{Name: "stage2", Clusters: [][][]models.Job{{{{Name: "j2"}}}}},
			{Name: "stage3", Clusters: [][][]models.Job{{{{Name: "j3"}}}}},
		},
	}

	err := r.Run(order, "repo", "main", "abc", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.RunCalls) != 3 {
		t.Fatalf("Run called %d times, want 3", len(mock.RunCalls))
	}

	want := []string{"stage1", "stage2", "stage3"}
	for i, name := range want {
		if mock.RunCalls[i].StageName != name {
			t.Errorf("RunCalls[%d].StageName = %q, want %q", i, mock.RunCalls[i].StageName, name)
		}
	}
}

func TestRunV1_AcquireOrCreateError(t *testing.T) {
	mock := runner_pool.NewMockRunnerPool()
	mock.AcquireOrCreateErr = errors.New("acquire failed")

	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages:   []models.StageExecutionOrder{{Name: "build", Clusters: [][][]models.Job{{{{Name: "job1"}}}}}},
	}

	err := r.Run(order, "repo", "main", "abc", false)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if len(mock.RunCalls) != 0 {
		t.Error("Run should not be called after AcquireOrCreate fails")
	}
}

func TestRunV1_RunError(t *testing.T) {
	mock := runner_pool.NewMockRunnerPool()
	mock.AcquireOrCreateReturn = &runner_pool.Worker{ID: "worker"}
	mock.RunErr = errors.New("run failed")

	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages:   []models.StageExecutionOrder{{Name: "build", Clusters: [][][]models.Job{{{{Name: "job1"}}}}}},
	}

	err := r.Run(order, "repo", "main", "abc", false)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if len(mock.ReleaseCalls) != 1 {
		t.Error("Release should be called after Run fails")
	}
}

func TestRunV1_ReleaseError(t *testing.T) {
	mock := runner_pool.NewMockRunnerPool()
	mock.AcquireOrCreateReturn = &runner_pool.Worker{ID: "worker"}
	mock.ReleaseErr = errors.New("release failed")

	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages:   []models.StageExecutionOrder{{Name: "build", Clusters: [][][]models.Job{{{{Name: "job1"}}}}}},
	}

	err := r.Run(order, "repo", "main", "abc", false)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRunV1_PassesCorrectParameters(t *testing.T) {
	mock := runner_pool.NewMockRunnerPool()
	mock.AcquireOrCreateReturn = &runner_pool.Worker{ID: "worker-123"}

	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	job := models.Job{Id: "job-id-1", Name: "test-job", Image: "golang:1.21", Script: []string{"go test"}}
	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "my-pipeline"},
		Stages:   []models.StageExecutionOrder{{Name: "test-stage", Clusters: [][][]models.Job{{{job}}}}},
	}

	_ = r.Run(order, "org/repo", "feature", "sha256", false)

	if len(mock.AcquireOrCreateCalls) != 1 || mock.AcquireOrCreateCalls[0] != "job-id-1" {
		t.Errorf("AcquireOrCreateCalls = %v, want [job-id-1]", mock.AcquireOrCreateCalls)
	}

	if len(mock.RunCalls) != 1 {
		t.Fatalf("RunCalls length = %d, want 1", len(mock.RunCalls))
	}

	rc := mock.RunCalls[0]

	if rc.WorkerID != "worker-123" {
		t.Errorf("WorkerID = %q, want %q", rc.WorkerID, "worker-123")
	}

	if rc.Repository != "org/repo" {
		t.Errorf("Repository = %q, want %q", rc.Repository, "org/repo")
	}

	if rc.Branch != "feature" {
		t.Errorf("Branch = %q, want %q", rc.Branch, "feature")
	}

	if rc.Commit != "sha256" {
		t.Errorf("Commit = %q, want %q", rc.Commit, "sha256")
	}

	if rc.PipelineName != "my-pipeline" {
		t.Errorf("PipelineName = %q, want %q", rc.PipelineName, "my-pipeline")
	}

	if rc.StageName != "test-stage" {
		t.Errorf("StageName = %q, want %q", rc.StageName, "test-stage")
	}

	if rc.Job.Name != "test-job" {
		t.Errorf("Job.Name = %q, want %q", rc.Job.Name, "test-job")
	}

	if len(mock.ReleaseCalls) != 1 {
		t.Fatalf("ReleaseCalls length = %d, want 1", len(mock.ReleaseCalls))
	}

	if !mock.ReleaseCalls[0].Reusable {
		t.Error("Release should be called with Reusable=true")
	}
}

func TestRunV1_DiamondPattern(t *testing.T) {
	mock := runner_pool.NewMockRunnerPool()
	mock.AcquireOrCreateReturn = &runner_pool.Worker{ID: "worker"}

	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages: []models.StageExecutionOrder{
			{
				Name: "build",
				Clusters: [][][]models.Job{{
					{{Name: "j1"}},
					{{Name: "j2"}, {Name: "j4"}},
					{{Name: "j3"}},
				}},
			},
		},
	}

	err := r.Run(order, "repo", "main", "abc", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.RunCalls) != 4 {
		t.Fatalf("RunCalls length = %d, want 4", len(mock.RunCalls))
	}

	if mock.RunCalls[0].Job.Name != "j1" {
		t.Errorf("first job should be j1, got %s", mock.RunCalls[0].Job.Name)
	}

	if mock.RunCalls[3].Job.Name != "j3" {
		t.Errorf("last job should be j3, got %s", mock.RunCalls[3].Job.Name)
	}

	middle := []string{mock.RunCalls[1].Job.Name, mock.RunCalls[2].Job.Name}
	hasJ2, hasJ4 := false, false

	for _, name := range middle {
		if name == "j2" {
			hasJ2 = true
		}

		if name == "j4" {
			hasJ4 = true
		}
	}

	if !hasJ2 || !hasJ4 {
		t.Errorf("j2 and j4 should run in parallel in middle, got %v", middle)
	}
}

func TestRunV1_WorkerIdPassedToRelease(t *testing.T) {
	mock := runner_pool.NewMockRunnerPool()
	mock.AcquireOrCreateReturn = &runner_pool.Worker{ID: "specific-worker-id"}

	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages:   []models.StageExecutionOrder{{Name: "build", Clusters: [][][]models.Job{{{{Name: "job1"}}}}}},
	}

	_ = r.Run(order, "repo", "main", "abc", false)

	if len(mock.ReleaseCalls) != 1 {
		t.Fatalf("ReleaseCalls length = %d, want 1", len(mock.ReleaseCalls))
	}

	if mock.ReleaseCalls[0].WorkerID != "specific-worker-id" {
		t.Errorf("Release WorkerID = %q, want %q", mock.ReleaseCalls[0].WorkerID, "specific-worker-id")
	}
}

// ConditionalMockRunnerPool wraps MockRunnerPool to support conditional error behavior
type ConditionalMockRunnerPool struct {
	*runner_pool.MockRunnerPool
	mu         sync.Mutex
	runCount   int
	RunErrFunc func(call runner_pool.RunCall, callIndex int) error
}

func (c *ConditionalMockRunnerPool) Run(workerID string, job models.Job, repo, branch, commit, pipeline, stage string) error {
	c.mu.Lock()
	c.runCount++
	idx := c.runCount
	c.mu.Unlock()

	call := runner_pool.RunCall{
		WorkerID:     workerID,
		Job:          job,
		Repository:   repo,
		Branch:       branch,
		Commit:       commit,
		PipelineName: pipeline,
		StageName:    stage,
	}

	if c.RunErrFunc != nil {
		return c.RunErrFunc(call, idx)
	}

	return c.MockRunnerPool.Run(workerID, job, repo, branch, commit, pipeline, stage)
}

func (c *ConditionalMockRunnerPool) GetRunCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.runCount
}

func TestRunV1_ErrorStopsSubsequentLevels(t *testing.T) {
	baseMock := runner_pool.NewMockRunnerPool()
	baseMock.AcquireOrCreateReturn = &runner_pool.Worker{ID: "worker"}

	mock := &ConditionalMockRunnerPool{
		MockRunnerPool: baseMock,
		RunErrFunc: func(_ runner_pool.RunCall, callIndex int) error {
			if callIndex == 2 {
				return errors.New("job2 failed")
			}

			return nil
		},
	}

	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages: []models.StageExecutionOrder{
			{
				Name: "build",
				Clusters: [][][]models.Job{{
					{{Name: "j1"}},
					{{Name: "j2"}},
					{{Name: "j3"}},
				}},
			},
		},
	}

	err := r.Run(order, "repo", "main", "abc", false)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if mock.GetRunCount() != 2 {
		t.Errorf("Run called %d times, want 2 (j3 should not run)", mock.GetRunCount())
	}
}

func TestRunV1_ErrorInOneClusterDoesNotStopOthers(t *testing.T) {
	baseMock := runner_pool.NewMockRunnerPool()
	baseMock.AcquireOrCreateReturn = &runner_pool.Worker{ID: "worker"}

	mock := &ConditionalMockRunnerPool{
		MockRunnerPool: baseMock,
		RunErrFunc: func(call runner_pool.RunCall, _ int) error {
			if call.Job.Name == "fail" {
				return errors.New("failed")
			}

			return nil
		},
	}

	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages: []models.StageExecutionOrder{
			{
				Name: "test",
				Clusters: [][][]models.Job{
					{{{Name: "fail"}}},
					{{{Name: "success"}}},
				},
			},
		},
	}

	err := r.Run(order, "repo", "main", "abc", false)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if mock.GetRunCount() < 2 {
		t.Error("both clusters should attempt execution")
	}
}

func TestRunV1_StageErrorStopsSubsequentStages(t *testing.T) {
	baseMock := runner_pool.NewMockRunnerPool()
	baseMock.AcquireOrCreateReturn = &runner_pool.Worker{ID: "worker"}

	var mu sync.Mutex

	stages := []string{}

	mock := &ConditionalMockRunnerPool{
		MockRunnerPool: baseMock,
		RunErrFunc: func(call runner_pool.RunCall, _ int) error {
			mu.Lock()

			stages = append(stages, call.StageName)

			mu.Unlock()

			if call.StageName == "stage2" {
				return errors.New("stage2 failed")
			}

			return nil
		},
	}

	r := &RunV1Impl{RunnerPool: mock, Ctx: context.Background()}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages: []models.StageExecutionOrder{
			{Name: "stage1", Clusters: [][][]models.Job{{{{Name: "j1"}}}}},
			{Name: "stage2", Clusters: [][][]models.Job{{{{Name: "j2"}}}}},
			{Name: "stage3", Clusters: [][][]models.Job{{{{Name: "j3"}}}}},
		},
	}

	err := r.Run(order, "repo", "main", "abc", false)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	for _, s := range stages {
		if s == "stage3" {
			t.Error("stage3 should not run after stage2 fails")
		}
	}
}
