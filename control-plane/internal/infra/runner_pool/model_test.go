package runner_pool

import (
	"testing"
	"time"
)

// === Worker State Constants ===

func TestWorkerStateConstants(t *testing.T) {
	tests := []struct {
		name     string
		state    WorkerState
		expected string
	}{
		{"idle state", StateIdle, "idle"},
		{"busy state", StateBusy, "busy"},
		{"tainted state", StateTainted, "tainted"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.state) != tt.expected {
				t.Errorf("got %s, want %s", tt.state, tt.expected)
			}
		})
	}
}

// === MarkBusy ===

func TestWorker_MarkBusy(t *testing.T) {
	w := &Worker{ID: "w1", State: StateIdle}
	before := time.Now()

	w.MarkBusy("job-123")

	if w.State != StateBusy {
		t.Errorf("State = %s, want %s", w.State, StateBusy)
	}

	if w.CurrentJob != "job-123" {
		t.Errorf("CurrentJob = %s, want job-123", w.CurrentJob)
	}

	if w.UseCount != 1 {
		t.Errorf("UseCount = %d, want 1", w.UseCount)
	}

	if w.LastUsedAt.Before(before) {
		t.Error("LastUsedAt was not updated")
	}
}

func TestWorker_MarkBusy_IncrementsUseCount(t *testing.T) {
	w := &Worker{ID: "w1", UseCount: 5}

	w.MarkBusy("job-1")
	w.MarkBusy("job-2")

	if w.UseCount != 7 {
		t.Errorf("UseCount = %d, want 7", w.UseCount)
	}
}

// === MarkIdle ===

func TestWorker_MarkIdle(t *testing.T) {
	w := &Worker{ID: "w1", State: StateBusy, CurrentJob: "job-123"}
	before := time.Now()

	w.MarkIdle()

	if w.State != StateIdle {
		t.Errorf("State = %s, want %s", w.State, StateIdle)
	}

	if w.CurrentJob != "" {
		t.Errorf("CurrentJob = %s, want empty", w.CurrentJob)
	}

	if w.LastUsedAt.Before(before) {
		t.Error("LastUsedAt was not updated")
	}
}

// === MarkTainted ===

func TestWorker_MarkTainted(t *testing.T) {
	w := &Worker{ID: "w1", State: StateBusy, CurrentJob: "job-123"}

	w.MarkTainted()

	if w.State != StateTainted {
		t.Errorf("State = %s, want %s", w.State, StateTainted)
	}

	if w.CurrentJob != "" {
		t.Errorf("CurrentJob = %s, want empty", w.CurrentJob)
	}
}

// === IdleDuration ===

func TestWorker_IdleDuration(t *testing.T) {
	tests := []struct {
		name         string
		state        WorkerState
		lastUsed     time.Time
		wantPositive bool
	}{
		{
			name:         "idle worker returns positive duration",
			state:        StateIdle,
			lastUsed:     time.Now().Add(-100 * time.Millisecond),
			wantPositive: true,
		},
		{
			name:         "tainted worker returns positive duration",
			state:        StateTainted,
			lastUsed:     time.Now().Add(-100 * time.Millisecond),
			wantPositive: true,
		},
		{
			name:         "busy worker returns zero",
			state:        StateBusy,
			lastUsed:     time.Now().Add(-100 * time.Millisecond),
			wantPositive: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &Worker{State: tt.state, LastUsedAt: tt.lastUsed}

			got := w.IdleDuration()

			if tt.wantPositive && got <= 0 {
				t.Errorf("IdleDuration() = %v, want positive", got)
			}

			if !tt.wantPositive && got != 0 {
				t.Errorf("IdleDuration() = %v, want 0", got)
			}
		})
	}
}

// === IsAvailable ===

func TestWorker_IsAvailable(t *testing.T) {
	tests := []struct {
		name  string
		state WorkerState
		want  bool
	}{
		{"idle is available", StateIdle, true},
		{"busy is not available", StateBusy, false},
		{"tainted is not available", StateTainted, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &Worker{State: tt.state}

			if got := w.IsAvailable(); got != tt.want {
				t.Errorf("IsAvailable() = %v, want %v", got, tt.want)
			}
		})
	}
}

// === Struct Initialization ===

func TestPoolConfig_Initialization(t *testing.T) {
	cfg := PoolConfig{
		IdleTTL:      5 * time.Minute,
		ReapInterval: 30 * time.Second,
		MaxWorkers:   10,
	}

	if cfg.IdleTTL != 5*time.Minute {
		t.Errorf("IdleTTL = %v, want 5m", cfg.IdleTTL)
	}

	if cfg.ReapInterval != 30*time.Second {
		t.Errorf("ReapInterval = %v, want 30s", cfg.ReapInterval)
	}

	if cfg.MaxWorkers != 10 {
		t.Errorf("MaxWorkers = %d, want 10", cfg.MaxWorkers)
	}
}

func TestPoolStats_Initialization(t *testing.T) {
	stats := PoolStats{
		TotalWorkers:   10,
		IdleWorkers:    5,
		BusyWorkers:    3,
		TaintedWorkers: 2,
		ReusedCount:    100,
		CreatedCount:   50,
		ReapedCount:    25,
	}

	if stats.TotalWorkers != 10 {
		t.Errorf("TotalWorkers = %d, want 10", stats.TotalWorkers)
	}

	if stats.IdleWorkers != 5 {
		t.Errorf("IdleWorkers = %d, want 5", stats.IdleWorkers)
	}

	if stats.BusyWorkers != 3 {
		t.Errorf("BusyWorkers = %d, want 3", stats.BusyWorkers)
	}

	if stats.TaintedWorkers != 2 {
		t.Errorf("TaintedWorkers = %d, want 2", stats.TaintedWorkers)
	}

	if stats.ReusedCount != 100 {
		t.Errorf("ReusedCount = %d, want 100", stats.ReusedCount)
	}

	if stats.CreatedCount != 50 {
		t.Errorf("CreatedCount = %d, want 50", stats.CreatedCount)
	}

	if stats.ReapedCount != 25 {
		t.Errorf("ReapedCount = %d, want 25", stats.ReapedCount)
	}
}

func TestWorker_Initialization(t *testing.T) {
	now := time.Now()
	w := Worker{
		ID:         "worker-1",
		State:      StateIdle,
		CreatedAt:  now,
		LastUsedAt: now,
		CurrentJob: "",
		UseCount:   0,
	}

	if w.ID != "worker-1" {
		t.Errorf("ID = %s, want worker-1", w.ID)
	}

	if w.State != StateIdle {
		t.Errorf("State = %s, want idle", w.State)
	}

	if !w.CreatedAt.Equal(now) {
		t.Error("CreatedAt not set correctly")
	}
}
