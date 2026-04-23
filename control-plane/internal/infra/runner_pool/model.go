package runner_pool

import (
	"sync"
	"time"
)

// WorkerState represents the current state of a worker
type WorkerState string

const (
	StateIdle    WorkerState = "idle"
	StateBusy    WorkerState = "busy"
	StateTainted WorkerState = "tainted"
)

// Worker represents a managed worker in the pool
type Worker struct {
	ID         string
	State      WorkerState
	CreatedAt  time.Time
	LastUsedAt time.Time
	CurrentJob string
	UseCount   int

	mu sync.RWMutex
}

func (w *Worker) MarkBusy(jobID string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.State = StateBusy
	w.CurrentJob = jobID
	w.LastUsedAt = time.Now()
	w.UseCount++
}

func (w *Worker) MarkIdle() {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.State = StateIdle
	w.CurrentJob = ""
	w.LastUsedAt = time.Now()
}

func (w *Worker) MarkTainted() {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.State = StateTainted
	w.CurrentJob = ""
}

func (w *Worker) IdleDuration() time.Duration {
	w.mu.RLock()
	defer w.mu.RUnlock()

	if w.State != StateIdle && w.State != StateTainted {
		return 0
	}

	return time.Since(w.LastUsedAt)
}

func (w *Worker) IsAvailable() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()

	return w.State == StateIdle
}

// PoolConfig defines pool behavior
type PoolConfig struct {
	IdleTTL      time.Duration
	ReapInterval time.Duration
	MaxWorkers   int
}

// PoolStats for observability
type PoolStats struct {
	TotalWorkers   int
	IdleWorkers    int
	BusyWorkers    int
	TaintedWorkers int
	ReusedCount    int64
	CreatedCount   int64
	ReapedCount    int64
}
