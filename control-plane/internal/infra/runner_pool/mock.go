package runner_pool

import (
	"cicd/control-plane/internal/models"
	"context"
	"sync"
)

var _ IRunnerPool = (*MockRunnerPool)(nil)

type MockRunnerPool struct {
	mu sync.Mutex

	// Return values
	StartErr              error
	AcquireReturn         *Worker
	CreateReturn          *Worker
	CreateErr             error
	AcquireOrCreateReturn *Worker
	AcquireOrCreateErr    error
	RunErr                error
	ReadLogsErr           error
	ReleaseErr            error
	StatsReturn           PoolStats
	ShutdownErr           error

	// Call tracking
	StartCalls           int
	AcquireCalls         []string
	CreateCalls          int
	AcquireOrCreateCalls []string
	RunCalls             []RunCall
	ReadLogsCalls        []string
	ReleaseCalls         []ReleaseCall
	StatsCalls           int
	ShutdownCalls        int
}

type RunCall struct {
	WorkerID     string
	Job          models.Job
	Repository   string
	Branch       string
	Commit       string
	PipelineName string
	StageName    string
}

type ReleaseCall struct {
	WorkerID string
	Reusable bool
}

func NewMockRunnerPool() *MockRunnerPool {
	return &MockRunnerPool{}
}

func (m *MockRunnerPool) Start(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.StartCalls++

	return m.StartErr
}

func (m *MockRunnerPool) Acquire(jobID string) *Worker {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.AcquireCalls = append(m.AcquireCalls, jobID)

	return m.AcquireReturn
}

func (m *MockRunnerPool) Create(ctx context.Context) (*Worker, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.CreateCalls++

	return m.CreateReturn, m.CreateErr
}

func (m *MockRunnerPool) AcquireOrCreate(ctx context.Context, jobID string) (*Worker, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.AcquireOrCreateCalls = append(m.AcquireOrCreateCalls, jobID)

	return m.AcquireOrCreateReturn, m.AcquireOrCreateErr
}

func (m *MockRunnerPool) Run(workerID string, job models.Job, repository, branch, commit, pipelineName, stageName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.RunCalls = append(m.RunCalls, RunCall{
		WorkerID:     workerID,
		Job:          job,
		Repository:   repository,
		Branch:       branch,
		Commit:       commit,
		PipelineName: pipelineName,
		StageName:    stageName,
	})

	return m.RunErr
}

func (m *MockRunnerPool) ReadLogs(workerID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.ReadLogsCalls = append(m.ReadLogsCalls, workerID)

	return m.ReadLogsErr
}

func (m *MockRunnerPool) Release(ctx context.Context, workerID string, reusable bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.ReleaseCalls = append(m.ReleaseCalls, ReleaseCall{
		WorkerID: workerID,
		Reusable: reusable,
	})

	return m.ReleaseErr
}

func (m *MockRunnerPool) Stats() PoolStats {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.StatsCalls++

	return m.StatsReturn
}

func (m *MockRunnerPool) Shutdown(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.ShutdownCalls++

	return m.ShutdownErr
}

func (m *MockRunnerPool) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.StartCalls = 0
	m.AcquireCalls = nil
	m.CreateCalls = 0
	m.AcquireOrCreateCalls = nil
	m.RunCalls = nil
	m.ReadLogsCalls = nil
	m.ReleaseCalls = nil
	m.StatsCalls = 0
	m.ShutdownCalls = 0
}
