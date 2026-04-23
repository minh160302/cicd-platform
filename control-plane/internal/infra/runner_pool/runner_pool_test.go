package runner_pool

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"cicd/control-plane/internal/models"
)

// === Mock Runner ===

type MockRunner struct {
	mu          sync.Mutex
	createCount int
	createIDs   []string
	createErr   error
	deleteErr   error
	deletedIDs  []string
	runErr      error
	readLogsErr error
}

// WaitForCompletion implements [runner.IRunner].
func (m *MockRunner) WaitForCompletion(workerId string) error {
	return nil
}

func (m *MockRunner) Create() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.createErr != nil {
		return "", m.createErr
	}

	m.createCount++
	id := fmt.Sprintf("worker-%d", m.createCount)
	m.createIDs = append(m.createIDs, id)

	return id, nil
}

func (m *MockRunner) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.deletedIDs = append(m.deletedIDs, id)

	return m.deleteErr
}

func (m *MockRunner) Run(string, models.Job, string, string, string, string, string) error {
	return m.runErr
}

func (m *MockRunner) ReadLogs(string) error {
	return m.readLogsErr
}

// === Test Helpers ===

func newTestConfig() PoolConfig {
	return PoolConfig{
		IdleTTL:      100 * time.Millisecond,
		ReapInterval: 50 * time.Millisecond,
		MaxWorkers:   5,
	}
}

func newTestManager(r *MockRunner) *Manager {
	return NewManager(r, newTestConfig())
}

// === NewManager ===

func TestNewManager(t *testing.T) {
	r := &MockRunner{}
	cfg := newTestConfig()

	m := NewManager(r, cfg)

	if m.runner != r {
		t.Error("runner not set")
	}

	if m.config != cfg {
		t.Error("config not set")
	}

	if m.workers == nil {
		t.Error("workers map not initialized")
	}
}

// === Start ===

func TestManager_Start(t *testing.T) {
	m := newTestManager(&MockRunner{})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err := m.Start(ctx)
	if err != nil {
		t.Errorf("Start() error = %v", err)
	}
}

// === Acquire ===

func TestManager_Acquire_ReturnsAvailableWorker(t *testing.T) {
	m := newTestManager(&MockRunner{})
	m.workers["w1"] = &Worker{ID: "w1", State: StateIdle}

	w := m.Acquire("job-1")

	if w == nil {
		t.Fatal("expected worker, got nil")
	}

	if w.ID != "w1" {
		t.Errorf("ID = %s, want w1", w.ID)
	}

	if w.State != StateBusy {
		t.Errorf("State = %s, want busy", w.State)
	}

	if w.CurrentJob != "job-1" {
		t.Errorf("CurrentJob = %s, want job-1", w.CurrentJob)
	}

	if m.reusedCount != 1 {
		t.Errorf("reusedCount = %d, want 1", m.reusedCount)
	}
}

func TestManager_Acquire_ReturnsNilWhenNoAvailable(t *testing.T) {
	m := newTestManager(&MockRunner{})
	m.workers["w1"] = &Worker{ID: "w1", State: StateBusy}

	w := m.Acquire("job-1")

	if w != nil {
		t.Error("expected nil, got worker")
	}
}

func TestManager_Acquire_ReturnsNilWhenEmpty(t *testing.T) {
	m := newTestManager(&MockRunner{})

	w := m.Acquire("job-1")

	if w != nil {
		t.Error("expected nil, got worker")
	}
}

// === Create ===

func TestManager_Create_Success(t *testing.T) {
	r := &MockRunner{}
	m := newTestManager(r)
	ctx := context.Background()

	w, err := m.Create(ctx)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if w.ID != "worker-1" {
		t.Errorf("ID = %s, want worker-1", w.ID)
	}

	if w.State != StateIdle {
		t.Errorf("State = %s, want idle", w.State)
	}

	if m.createdCount != 1 {
		t.Errorf("createdCount = %d, want 1", m.createdCount)
	}

	if _, ok := m.workers["worker-1"]; !ok {
		t.Error("worker not added to map")
	}
}

func TestManager_Create_MaxWorkersReached(t *testing.T) {
	r := &MockRunner{}
	cfg := PoolConfig{MaxWorkers: 1}
	m := NewManager(r, cfg)
	m.workers["existing"] = &Worker{ID: "existing"}

	_, err := m.Create(context.Background())

	if !errors.Is(err, ErrNoWorkerAvailable) {
		t.Errorf("error = %v, want ErrNoWorkerAvailable", err)
	}
}

func TestManager_Create_RunnerError(t *testing.T) {
	r := &MockRunner{createErr: errors.New("create failed")}
	m := newTestManager(r)

	_, err := m.Create(context.Background())
	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestManager_Create_NoMaxWorkerLimit(t *testing.T) {
	r := &MockRunner{}
	cfg := PoolConfig{MaxWorkers: 0} // No limit
	m := NewManager(r, cfg)
	m.workers["w1"] = &Worker{}
	m.workers["w2"] = &Worker{}

	w, err := m.Create(context.Background())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if w == nil {
		t.Error("expected worker")
	}
}

// === AcquireOrCreate ===

func TestManager_AcquireOrCreate_AcquiresExisting(t *testing.T) {
	r := &MockRunner{}
	m := newTestManager(r)
	m.workers["w1"] = &Worker{ID: "w1", State: StateIdle}

	w, err := m.AcquireOrCreate(context.Background(), "job-1")
	if err != nil {
		t.Fatalf("error = %v", err)
	}

	if w.ID != "w1" {
		t.Errorf("ID = %s, want w1", w.ID)
	}

	if r.createCount != 0 {
		t.Error("should not have created new worker")
	}
}

func TestManager_AcquireOrCreate_CreatesNew(t *testing.T) {
	r := &MockRunner{}
	m := newTestManager(r)

	w, err := m.AcquireOrCreate(context.Background(), "job-1")
	if err != nil {
		t.Fatalf("error = %v", err)
	}

	if w.State != StateBusy {
		t.Errorf("State = %s, want busy", w.State)
	}

	if w.CurrentJob != "job-1" {
		t.Errorf("CurrentJob = %s, want job-1", w.CurrentJob)
	}
}

func TestManager_AcquireOrCreate_CreateError(t *testing.T) {
	r := &MockRunner{createErr: errors.New("fail")}
	m := newTestManager(r)

	_, err := m.AcquireOrCreate(context.Background(), "job-1")
	if err == nil {
		t.Error("expected error")
	}
}

// === Run ===

func TestManager_Run_DelegatesToRunner(t *testing.T) {
	r := &MockRunner{}
	m := newTestManager(r)

	err := m.Run("w1", models.Job{}, "repo", "main", "abc123", "pipe", "stage")
	if err != nil {
		t.Errorf("Run() error = %v", err)
	}
}

func TestManager_Run_ReturnsRunnerError(t *testing.T) {
	r := &MockRunner{runErr: errors.New("run failed")}
	m := newTestManager(r)

	err := m.Run("w1", models.Job{}, "repo", "main", "abc123", "pipe", "stage")
	if err == nil {
		t.Error("expected error")
	}
}

// === ReadLogs ===

func TestManager_ReadLogs_DelegatesToRunner(t *testing.T) {
	r := &MockRunner{}
	m := newTestManager(r)

	err := m.ReadLogs("w1")
	if err != nil {
		t.Errorf("ReadLogs() error = %v", err)
	}
}

func TestManager_ReadLogs_ReturnsRunnerError(t *testing.T) {
	r := &MockRunner{readLogsErr: errors.New("logs failed")}
	m := newTestManager(r)

	err := m.ReadLogs("w1")
	if err == nil {
		t.Error("expected error")
	}
}

// === Release ===

func TestManager_Release_MarksIdle(t *testing.T) {
	m := newTestManager(&MockRunner{})
	m.workers["w1"] = &Worker{ID: "w1", State: StateBusy}

	err := m.Release(context.Background(), "w1", true)
	if err != nil {
		t.Fatalf("Release() error = %v", err)
	}

	if m.workers["w1"].State != StateIdle {
		t.Error("worker should be idle")
	}
}

func TestManager_Release_DestroysNonReusable(t *testing.T) {
	r := &MockRunner{}
	m := newTestManager(r)
	m.workers["w1"] = &Worker{ID: "w1", State: StateBusy}

	err := m.Release(context.Background(), "w1", false)
	if err != nil {
		t.Fatalf("Release() error = %v", err)
	}

	if _, ok := m.workers["w1"]; ok {
		t.Error("worker should be removed")
	}

	if len(r.deletedIDs) != 1 || r.deletedIDs[0] != "w1" {
		t.Error("runner.Delete not called")
	}
}

func TestManager_Release_WorkerNotFound(t *testing.T) {
	m := newTestManager(&MockRunner{})

	err := m.Release(context.Background(), "unknown", true)

	if !errors.Is(err, ErrWorkerNotFound) {
		t.Errorf("error = %v, want ErrWorkerNotFound", err)
	}
}

// === Stats ===

func TestManager_Stats(t *testing.T) {
	m := newTestManager(&MockRunner{})
	m.workers["w1"] = &Worker{ID: "w1", State: StateIdle}
	m.workers["w2"] = &Worker{ID: "w2", State: StateBusy}
	m.workers["w3"] = &Worker{ID: "w3", State: StateBusy}
	m.workers["w4"] = &Worker{ID: "w4", State: StateTainted}
	m.reusedCount = 10
	m.createdCount = 20
	m.reapedCount = 5

	stats := m.Stats()

	if stats.TotalWorkers != 4 {
		t.Errorf("TotalWorkers = %d, want 4", stats.TotalWorkers)
	}

	if stats.IdleWorkers != 1 {
		t.Errorf("IdleWorkers = %d, want 1", stats.IdleWorkers)
	}

	if stats.BusyWorkers != 2 {
		t.Errorf("BusyWorkers = %d, want 2", stats.BusyWorkers)
	}

	if stats.TaintedWorkers != 1 {
		t.Errorf("TaintedWorkers = %d, want 1", stats.TaintedWorkers)
	}

	if stats.ReusedCount != 10 {
		t.Errorf("ReusedCount = %d, want 10", stats.ReusedCount)
	}

	if stats.CreatedCount != 20 {
		t.Errorf("CreatedCount = %d, want 20", stats.CreatedCount)
	}

	if stats.ReapedCount != 5 {
		t.Errorf("ReapedCount = %d, want 5", stats.ReapedCount)
	}
}

// === Reaper ===

func TestManager_Reap_ReapsIdleWorkers(t *testing.T) {
	r := &MockRunner{}
	m := newTestManager(r)
	m.workers["w1"] = &Worker{
		ID:         "w1",
		State:      StateIdle,
		LastUsedAt: time.Now().Add(-1 * time.Hour),
	}

	m.reap(context.Background())

	if _, ok := m.workers["w1"]; ok {
		t.Error("idle worker should be reaped")
	}

	if m.reapedCount != 1 {
		t.Errorf("reapedCount = %d, want 1", m.reapedCount)
	}
}

func TestManager_Reap_ReapsTaintedWorkers(t *testing.T) {
	r := &MockRunner{}
	m := newTestManager(r)
	m.workers["w1"] = &Worker{
		ID:         "w1",
		State:      StateTainted,
		LastUsedAt: time.Now().Add(-1 * time.Hour),
	}

	m.reap(context.Background())

	if _, ok := m.workers["w1"]; ok {
		t.Error("tainted worker should be reaped")
	}
}

func TestManager_Reap_SkipsBusyWorkers(t *testing.T) {
	r := &MockRunner{}
	m := newTestManager(r)
	m.workers["w1"] = &Worker{
		ID:         "w1",
		State:      StateBusy,
		LastUsedAt: time.Now().Add(-1 * time.Hour),
	}

	m.reap(context.Background())

	if _, ok := m.workers["w1"]; !ok {
		t.Error("busy worker should not be reaped")
	}
}

func TestManager_Reap_SkipsRecentIdleWorkers(t *testing.T) {
	r := &MockRunner{}
	m := newTestManager(r)
	m.workers["w1"] = &Worker{
		ID:         "w1",
		State:      StateIdle,
		LastUsedAt: time.Now(),
	}

	m.reap(context.Background())

	if _, ok := m.workers["w1"]; !ok {
		t.Error("recent idle worker should not be reaped")
	}
}

func TestManager_Reap_ContinuesOnDeleteError(t *testing.T) {
	r := &MockRunner{deleteErr: errors.New("delete failed")}
	m := newTestManager(r)
	m.workers["w1"] = &Worker{
		ID:         "w1",
		State:      StateIdle,
		LastUsedAt: time.Now().Add(-1 * time.Hour),
	}
	m.workers["w2"] = &Worker{
		ID:         "w2",
		State:      StateIdle,
		LastUsedAt: time.Now().Add(-1 * time.Hour),
	}

	m.reap(context.Background())

	if m.reapedCount != 0 {
		t.Errorf("reapedCount = %d, want 0 (delete failed)", m.reapedCount)
	}
}

func TestManager_ReaperLoop_StopsOnContextCancel(t *testing.T) {
	m := newTestManager(&MockRunner{})
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})

	go func() {
		m.reaperLoop(ctx)
		close(done)
	}()

	cancel()

	select {
	case <-done:
		// Success
	case <-time.After(time.Second):
		t.Error("reaperLoop did not stop")
	}
}

func TestManager_ReaperLoop_ReapsPeriodically(t *testing.T) {
	r := &MockRunner{}
	cfg := PoolConfig{
		IdleTTL:      1 * time.Millisecond,
		ReapInterval: 10 * time.Millisecond,
		MaxWorkers:   5,
	}
	m := NewManager(r, cfg)
	m.workers["w1"] = &Worker{
		ID:         "w1",
		State:      StateIdle,
		LastUsedAt: time.Now().Add(-1 * time.Hour),
	}

	ctx, cancel := context.WithCancel(context.Background())
	go m.reaperLoop(ctx)

	time.Sleep(50 * time.Millisecond)
	cancel()

	if _, ok := m.workers["w1"]; ok {
		t.Error("worker should have been reaped")
	}
}

// === Shutdown ===

func TestManager_Shutdown_DestroysAllWorkers(t *testing.T) {
	r := &MockRunner{}
	m := newTestManager(r)
	m.workers["w1"] = &Worker{ID: "w1"}
	m.workers["w2"] = &Worker{ID: "w2"}

	err := m.Shutdown(context.Background())
	if err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}

	if len(m.workers) != 0 {
		t.Errorf("workers remaining = %d, want 0", len(m.workers))
	}

	if len(r.deletedIDs) != 2 {
		t.Errorf("deleted count = %d, want 2", len(r.deletedIDs))
	}
}

func TestManager_Shutdown_ReturnsErrorOnFailure(t *testing.T) {
	r := &MockRunner{deleteErr: errors.New("delete failed")}
	m := newTestManager(r)
	m.workers["w1"] = &Worker{ID: "w1"}

	err := m.Shutdown(context.Background())
	if err == nil {
		t.Error("expected error")
	}
}

func TestManager_Shutdown_EmptyPool(t *testing.T) {
	m := newTestManager(&MockRunner{})

	err := m.Shutdown(context.Background())
	if err != nil {
		t.Errorf("Shutdown() error = %v", err)
	}
}

// === Error Variables ===

func TestErrorVariables(t *testing.T) {
	if ErrNoWorkerAvailable.Error() != "no worker available" {
		t.Error("ErrNoWorkerAvailable message incorrect")
	}

	if ErrWorkerNotFound.Error() != "worker not found" {
		t.Error("ErrWorkerNotFound message incorrect")
	}
}
