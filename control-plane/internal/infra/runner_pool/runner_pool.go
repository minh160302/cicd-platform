package runner_pool

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"cicd/control-plane/internal/infra/runner"
	"cicd/control-plane/internal/models"
)

var (
	ErrNoWorkerAvailable = errors.New("no worker available")
	ErrWorkerNotFound    = errors.New("worker not found")
)

var _ IRunnerPool = (*Manager)(nil)

type Manager struct {
	runner runner.IRunner
	config PoolConfig

	mu      sync.RWMutex
	workers map[string]*Worker

	reusedCount  int64
	createdCount int64
	reapedCount  int64
}

func NewManager(runner runner.IRunner, config PoolConfig) *Manager {
	return &Manager{
		runner:  runner,
		config:  config,
		workers: make(map[string]*Worker),
	}
}

func (m *Manager) Start(ctx context.Context) error {
	go m.reaperLoop(ctx)
	return nil
}

func (m *Manager) Acquire(jobID string) *Worker {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, w := range m.workers {
		if w.IsAvailable() {
			w.MarkBusy(jobID)

			m.reusedCount++

			slog.Debug(fmt.Sprintf("ACQUIRE %s", w.ID))

			return w
		}
	}

	return nil
}

func (m *Manager) Create(ctx context.Context) (*Worker, error) {
	slog.Debug("CREATE")
	m.mu.RLock()
	count := len(m.workers)
	m.mu.RUnlock()

	if m.config.MaxWorkers > 0 && count >= m.config.MaxWorkers {
		return nil, ErrNoWorkerAvailable
	}

	id, err := m.runner.Create()
	if err != nil {
		return nil, err
	}

	w := &Worker{
		ID:         id,
		State:      StateIdle,
		CreatedAt:  time.Now(),
		LastUsedAt: time.Now(),
		UseCount:   0,
	}

	m.mu.Lock()
	m.workers[id] = w
	m.createdCount++
	m.mu.Unlock()

	return w, nil
}

func (m *Manager) AcquireOrCreate(ctx context.Context, jobID string) (*Worker, error) {
	if w := m.Acquire(jobID); w != nil {
		return w, nil
	}

	w, err := m.Create(ctx)
	if err != nil {
		return nil, err
	}

	w.MarkBusy(jobID)

	return w, nil
}

func (m *Manager) Run(workerID string, job models.Job, repository, branch, commit, pipelineName, stageName string) error {
	return m.runner.Run(workerID, job, repository, branch, commit, pipelineName, stageName)
}

func (m *Manager) ReadLogs(workerID string) error {
	return m.runner.ReadLogs(workerID)
}

func (m *Manager) Release(ctx context.Context, workerID string, reusable bool) error {
	m.mu.Lock()
	w, ok := m.workers[workerID]
	m.mu.Unlock()

	if !ok {
		return ErrWorkerNotFound
	}

	if !reusable {
		return m.destroyWorker(ctx, w)
	}

	w.MarkIdle()

	return nil
}

func (m *Manager) Stats() PoolStats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := PoolStats{
		ReusedCount:  m.reusedCount,
		CreatedCount: m.createdCount,
		ReapedCount:  m.reapedCount,
	}

	for _, w := range m.workers {
		stats.TotalWorkers++

		switch w.State {
		case StateIdle:
			stats.IdleWorkers++
		case StateBusy:
			stats.BusyWorkers++
		case StateTainted:
			stats.TaintedWorkers++
		}
	}

	return stats
}

func (m *Manager) destroyWorker(_ context.Context, w *Worker) error {
	m.mu.Lock()
	delete(m.workers, w.ID)
	m.mu.Unlock()

	slog.Debug(fmt.Sprintf("Deleting worker %s", w.ID))

	return m.runner.Delete(w.ID)
}

func (m *Manager) reaperLoop(ctx context.Context) {
	ticker := time.NewTicker(m.config.ReapInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.reap(ctx)
		}
	}
}

func (m *Manager) reap(ctx context.Context) {
	slog.Debug("Start reaping workers ...")
	m.mu.RLock()

	var toReap []*Worker

	for _, w := range m.workers {
		if w.State != StateIdle && w.State != StateTainted {
			continue
		}

		if w.IdleDuration() > m.config.IdleTTL {
			toReap = append(toReap, w)
		}
	}

	m.mu.RUnlock()

	for _, w := range toReap {
		if err := m.destroyWorker(ctx, w); err != nil {
			continue
		}

		m.mu.Lock()
		m.reapedCount++
		m.mu.Unlock()
	}
}

func (m *Manager) Shutdown(ctx context.Context) error {
	slog.Debug("shutting down runnner pool...")
	m.mu.Lock()

	workers := make([]*Worker, 0, len(m.workers))
	for _, w := range m.workers {
		workers = append(workers, w)
	}

	m.mu.Unlock()

	var errs []error

	for _, w := range workers {
		if err := m.destroyWorker(ctx, w); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return nil
}
