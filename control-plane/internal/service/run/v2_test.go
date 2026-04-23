package run

import (
	"cicd/control-plane/internal/infra/cache"
	"cicd/control-plane/internal/infra/runner"
	"cicd/control-plane/internal/models"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRunV2_NilExecutionOrder(t *testing.T) {
	r := &RunV2Impl{Runner: &runner.MockRunner{}}

	err := r.Run(nil, "repo", "branch", "commit", false)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRunV2_EmptyStages(t *testing.T) {
	r := &RunV2Impl{
		Ctx:    nil,
		Runner: &runner.MockRunner{},
		Cache: &cache.MockCache{
			EvalVal: cache.ClaimResultClaimed,
			EvalErr: nil,
		},
	}

	err := r.Run(&models.ExecutionOrder{Stages: []models.StageExecutionOrder{}}, "repo", "branch", "", false)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRunV2_SingleStage_SingleCluster_SingleJob(t *testing.T) {
	createCount, runCount, deleteCount := 0, 0, 0
	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			createCount++
			return "runner-1", nil
		},
		RunFunc: func(_ string, _ models.Job, _, _, _, _, _ string) error {
			runCount++
			return nil
		},
		DeleteFunc: func(_ string) error {
			deleteCount++
			return nil
		},
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc123", Err: nil},
		},
	}}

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

	if createCount != 1 || runCount != 1 {
		t.Errorf("Create=%d Run=%d, want 1 each", createCount, runCount)
	}

	// V2 specific: Delete should NEVER be called
	if deleteCount != 0 {
		t.Errorf("Delete called %d times, want 0 (v2 doesn't clean up)", deleteCount)
	}
}

func TestRunV2_SingleStage_SingleCluster_SingleJob_Cancelled(t *testing.T) {
	createCount, runCount, deleteCount := 0, 0, 0
	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			createCount++
			return "runner-1", nil
		},
		RunFunc: func(_ string, _ models.Job, _, _, _, _, _ string) error {
			runCount++
			return nil
		},
		DeleteFunc: func(_ string) error {
			deleteCount++
			return nil
		},
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc123_latest_commit", Err: nil},
		},
	}}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages: []models.StageExecutionOrder{
			{Name: "build", Clusters: [][][]models.Job{{{models.Job{Name: "job1"}}}}},
		},
	}

	err := r.Run(order, "repo", "main", "abc123", false)
	assert.ErrorContains(t, err, "pipeline is cancelled because the current SHA abc123 is not the latest commit")
}

func TestRunV2_SingleStage_SingleCluster_SingleJob_Cached(t *testing.T) {
	createCount, runCount, deleteCount := 0, 0, 0
	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			createCount++
			return "runner-1", nil
		},
		RunFunc: func(_ string, _ models.Job, _, _, _, _, _ string) error {
			runCount++
			return nil
		},
		DeleteFunc: func(_ string) error {
			deleteCount++
			return nil
		},
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultCached,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc123", Err: nil},
			"exec:repo:abc123:pipeline":   {Val: "success", Err: nil},
		},
	}}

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

	// No execution
	if createCount != 0 || runCount != 0 {
		t.Errorf("Create=%d Run=%d, want 0 each", createCount, runCount)
	}
}

func TestRunV2_SingleStage_SingleCluster_SingleJob_Attach(t *testing.T) {
	createCount, runCount, deleteCount := 0, 0, 0
	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			createCount++
			return "runner-1", nil
		},
		RunFunc: func(_ string, _ models.Job, _, _, _, _, _ string) error {
			runCount++
			return nil
		},
		DeleteFunc: func(_ string) error {
			deleteCount++
			return nil
		},
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultAttach,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc123", Err: nil},
			"exec:repo:abc123:pipeline":   {Val: "pending", Err: nil},
		},
		SubscribeResults: map[string]cache.SubscribeResult{
			"done:repo:abc123:pipeline": {Val: "success", Err: nil},
		},
		PublishCalls: []cache.PublishCall{{Channel: "done:repo:abc123:pipeline", Message: "success"}},
	}}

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

	if createCount != 0 || runCount != 0 {
		t.Errorf("Create=%d Run=%d, want 0 each", createCount, runCount)
	}
}

func TestRunV2_DeleteNeverCalled(t *testing.T) {
	deleteCalled := false
	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			return "runner", nil
		},
		RunFunc: func(_ string, _ models.Job, _, _, _, _, _ string) error {
			return nil
		},
		DeleteFunc: func(_ string) error {
			deleteCalled = true
			return nil
		},
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc", Err: nil},
		},
	}}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages: []models.StageExecutionOrder{
			{
				Name: "test",
				Clusters: [][][]models.Job{
					{{{Name: "j1"}}, {{Name: "j2"}}, {{Name: "j3"}}},
					{{{Name: "j4"}}},
				},
			},
		},
	}

	_ = r.Run(order, "repo", "main", "abc", false)

	if deleteCalled {
		t.Error("Delete should NEVER be called in v2 (debugging mode)")
	}
}

func TestRunV2_SingleCluster_LevelsRunSequentially(t *testing.T) {
	var (
		mu    sync.Mutex
		order []string
	)

	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			return "runner", nil
		},
		RunFunc: func(_ string, job models.Job, _, _, _, _, _ string) error {
			mu.Lock()

			order = append(order, "create-"+job.Name)
			order = append(order, "run-"+job.Name)

			mu.Unlock()

			return nil
		},
		DeleteFunc: func(_ string) error { return nil },
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc", Err: nil},
		},
	}}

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

	want := []string{"create-j1", "run-j1", "create-j2", "run-j2", "create-j3", "run-j3"}
	for i := range want {
		if order[i] != want[i] {
			t.Errorf("call[%d] = %q, want %q", i, order[i], want[i])
		}
	}
}

func TestRunV2_ParallelJobsWithinLevel(t *testing.T) {
	var mu sync.Mutex

	count := 0

	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			mu.Lock()

			count++

			mu.Unlock()

			return "runner", nil
		},
		RunFunc:    func(_ string, _ models.Job, _, _, _, _, _ string) error { return nil },
		DeleteFunc: func(_ string) error { return nil },
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc", Err: nil},
		},
	}}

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

	if count != 5 {
		t.Errorf("Create called %d times, want 5", count)
	}
}

func TestRunV2_MultipleClusters_RunInParallel(t *testing.T) {
	var mu sync.Mutex

	count := 0

	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			mu.Lock()

			count++

			mu.Unlock()

			return "runner", nil
		},
		RunFunc:    func(_ string, _ models.Job, _, _, _, _, _ string) error { return nil },
		DeleteFunc: func(_ string) error { return nil },
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc", Err: nil},
		},
	}}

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

	if count != 6 {
		t.Errorf("Create called %d times, want 6", count)
	}
}

func TestRunV2_MultipleStages_RunSequentially(t *testing.T) {
	var (
		mu     sync.Mutex
		stages []string
	)

	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			return "runner", nil
		},
		RunFunc: func(_ string, _ models.Job, _, _, _, _, stageName string) error {
			mu.Lock()

			stages = append(stages, stageName)

			mu.Unlock()

			return nil
		},
		DeleteFunc: func(_ string) error { return nil },
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc", Err: nil},
		},
	}}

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

	want := []string{"stage1", "stage2", "stage3"}
	for i := range want {
		if stages[i] != want[i] {
			t.Errorf("stage[%d] = %q, want %q", i, stages[i], want[i])
		}
	}
}

func TestRunV2_CreateError(t *testing.T) {
	runCalled := false
	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			return "", errors.New("create failed")
		},
		RunFunc: func(_ string, _ models.Job, _, _, _, _, _ string) error {
			runCalled = true
			return nil
		},
		DeleteFunc: func(_ string) error { return nil },
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc", Err: nil},
		},
	}}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages:   []models.StageExecutionOrder{{Name: "build", Clusters: [][][]models.Job{{{{Name: "job1"}}}}}},
	}

	err := r.Run(order, "repo", "main", "abc", false)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if runCalled {
		t.Error("Run should not be called after Create fails")
	}
}

func TestRunV2_RunError(t *testing.T) {
	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) { return "runner", nil },
		RunFunc:    func(_ string, _ models.Job, _, _, _, _, _ string) error { return errors.New("run failed") },
		DeleteFunc: func(_ string) error { return nil },
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc", Err: nil},
		},
	}}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages:   []models.StageExecutionOrder{{Name: "build", Clusters: [][][]models.Job{{{{Name: "job1"}}}}}},
	}

	err := r.Run(order, "repo", "main", "abc", false)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRunV2_ErrorStopsSubsequentLevels(t *testing.T) {
	var mu sync.Mutex

	callCount := 0

	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			return "runner", nil
		},
		RunFunc: func(_ string, job models.Job, _, _, _, _, _ string) error {
			mu.Lock()

			callCount++
			cnt := callCount

			mu.Unlock()

			if cnt == 2 {
				return errors.New("job2 failed")
			}

			return nil
		},
		DeleteFunc: func(_ string) error { return nil },
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc", Err: nil},
		},
	}}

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

	if callCount != 2 {
		t.Errorf("Run called %d times, want 2 (j3 should not run)", callCount)
	}
}

func TestRunV2_ErrorInOneClusterDoesNotStopOthers(t *testing.T) {
	var mu sync.Mutex

	count := 0

	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			return "runner", nil
		},
		RunFunc: func(_ string, job models.Job, _, _, _, _, _ string) error {
			mu.Lock()

			count++

			mu.Unlock()

			if job.Name == "fail" {
				return errors.New("failed")
			}

			return nil
		},
		DeleteFunc: func(_ string) error { return nil },
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc", Err: nil},
		},
	}}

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

	if count < 2 {
		t.Error("both clusters should attempt execution")
	}
}

func TestRunV2_StageErrorStopsSubsequentStages(t *testing.T) {
	var (
		mu     sync.Mutex
		stages []string
	)

	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			return "runner", nil
		},
		RunFunc: func(_ string, _ models.Job, _, _, _, _, stageName string) error {
			mu.Lock()

			stages = append(stages, stageName)

			mu.Unlock()

			if stageName == "stage2" {
				return errors.New("stage2 failed")
			}

			return nil
		},
		DeleteFunc: func(_ string) error { return nil },
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc", Err: nil},
		},
	}}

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

func TestRunV2_PassesCorrectParameters(t *testing.T) {
	var captured struct {
		job                             models.Job
		repo, branch, commit, pipe, stg string
	}

	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			return "id", nil
		},
		RunFunc: func(_ string, job models.Job, repo, branch, commit, pipe, stg string) error {
			captured.job = job
			captured.repo, captured.branch, captured.commit = repo, branch, commit
			captured.pipe, captured.stg = pipe, stg

			return nil
		},
		DeleteFunc: func(_ string) error { return nil },
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:org/repo:feature:my-pipeline": {Val: "sha256", Err: nil},
		},
	}}

	job := models.Job{Name: "test-job", Image: "golang:1.21", Script: []string{"go test"}}
	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "my-pipeline"},
		Stages:   []models.StageExecutionOrder{{Name: "test-stage", Clusters: [][][]models.Job{{{job}}}}},
	}

	_ = r.Run(order, "org/repo", "feature", "sha256", false)

	if captured.repo != "org/repo" {
		t.Errorf("Repository = %q, want %q", captured.repo, "org/repo")
	}

	if captured.branch != "feature" {
		t.Errorf("Branch = %q, want %q", captured.branch, "feature")
	}

	if captured.commit != "sha256" {
		t.Errorf("Commit = %q, want %q", captured.commit, "sha256")
	}

	if captured.pipe != "my-pipeline" {
		t.Errorf("PipelineName = %q, want %q", captured.pipe, "my-pipeline")
	}

	if captured.stg != "test-stage" {
		t.Errorf("StageName = %q, want %q", captured.stg, "test-stage")
	}

	if captured.job.Name != "test-job" {
		t.Errorf("Job.Name = %q, want %q", captured.job.Name, "test-job")
	}
}

func TestRunV2_DiamondPattern(t *testing.T) {
	var (
		mu        sync.Mutex
		execOrder []string
	)

	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			return "runner", nil
		},
		RunFunc: func(_ string, job models.Job, _, _, _, _, _ string) error {
			mu.Lock()

			execOrder = append(execOrder, job.Name)

			mu.Unlock()

			return nil
		},
		DeleteFunc: func(_ string) error { return nil },
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc", Err: nil},
		},
	}}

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

	if execOrder[0] != "j1" {
		t.Errorf("first job should be j1, got %s", execOrder[0])
	}

	if execOrder[3] != "j3" {
		t.Errorf("last job should be j3, got %s", execOrder[3])
	}

	middle := execOrder[1:3]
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

func TestRunV2_NoCleanupOnError(t *testing.T) {
	deleteCount := 0
	mock := &runner.MockRunner{
		CreateFunc: func() (string, error) {
			return "runner", nil
		},
		RunFunc: func(_ string, job models.Job, _, _, _, _, _ string) error {
			if job.Name == "failing-job" {
				return errors.New("intentional failure")
			}

			return nil
		},
		DeleteFunc: func(_ string) error {
			deleteCount++
			return nil
		},
	}
	r := &RunV2Impl{Runner: mock, Cache: &cache.MockCache{
		EvalVal: cache.ClaimResultClaimed,
		EvalErr: nil,
		GetResults: map[string]cache.GetResult{
			"pipeline:repo:main:pipeline": {Val: "abc", Err: nil},
		},
	}}

	order := &models.ExecutionOrder{
		Pipeline: models.Pipeline{Name: "pipeline"},
		Stages: []models.StageExecutionOrder{
			{
				Name: "test",
				Clusters: [][][]models.Job{
					{{{Name: "success-job"}}},
					{{{Name: "failing-job"}}},
				},
			},
		},
	}

	_ = r.Run(order, "repo", "main", "abc", false)

	if deleteCount != 0 {
		t.Errorf("Delete called %d times even on error, want 0 (v2 never cleans up)", deleteCount)
	}
}
