package cache

import (
	"context"
	"sync"
	"time"
)

// MockCache is a test double for ICache.
// Every method records its call and returns the pre-configured response.
type MockCache struct {
	mu sync.Mutex

	// Stubbed return values — set these before exercising the code under test.
	SetErr       error
	GetVal       string
	GetErr       error
	DelErr       error
	PublishErr   error
	SubscribeVal string
	SubscribeErr error
	EvalVal      any
	EvalErr      error
	CloseErr     error

	// Per-key stubs (checked first; fall back to the flat fields above).
	GetResults       map[string]GetResult
	SubscribeResults map[string]SubscribeResult
	EvalResults      map[string]EvalResult

	// Recorded calls — assert on these after the test.
	SetCalls       []SetCall
	GetCalls       []GetCall
	DelCalls       []DelCall
	PublishCalls   []PublishCall
	SubscribeCalls []SubscribeCall
	EvalCalls      []EvalCall
	CloseCalls     int
}

type GetResult struct {
	Val string
	Err error
}

type SubscribeResult struct {
	Val string
	Err error
}

type EvalResult struct {
	Val any
	Err error
}

type SetCall struct {
	Key, Value string
	TTL        time.Duration
}

type GetCall struct {
	Key string
}

type DelCall struct {
	Keys []string
}

type PublishCall struct {
	Channel, Message string
}

type SubscribeCall struct {
	Channel string
}

type EvalCall struct {
	Script string
	Keys   []string
	Args   []any
}

func NewMockCache() *MockCache {
	return &MockCache{
		GetResults:       make(map[string]GetResult),
		SubscribeResults: make(map[string]SubscribeResult),
		EvalResults:      make(map[string]EvalResult),
	}
}

func (m *MockCache) Set(_ context.Context, key, value string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.SetCalls = append(m.SetCalls, SetCall{Key: key, Value: value, TTL: ttl})

	return m.SetErr
}

func (m *MockCache) Get(_ context.Context, key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.GetCalls = append(m.GetCalls, GetCall{Key: key})
	if r, ok := m.GetResults[key]; ok {
		return r.Val, r.Err
	}

	return m.GetVal, m.GetErr
}

func (m *MockCache) Del(_ context.Context, keys ...string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.DelCalls = append(m.DelCalls, DelCall{Keys: keys})

	return m.DelErr
}

func (m *MockCache) Publish(_ context.Context, channel, message string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.PublishCalls = append(m.PublishCalls, PublishCall{Channel: channel, Message: message})

	return m.PublishErr
}

func (m *MockCache) Subscribe(_ context.Context, channel string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.SubscribeCalls = append(m.SubscribeCalls, SubscribeCall{Channel: channel})
	if r, ok := m.SubscribeResults[channel]; ok {
		return r.Val, r.Err
	}

	return m.SubscribeVal, m.SubscribeErr
}

func (m *MockCache) Eval(_ context.Context, script string, keys []string, args ...any) (any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.EvalCalls = append(m.EvalCalls, EvalCall{Script: script, Keys: keys, Args: args})
	if r, ok := m.EvalResults[script]; ok {
		return r.Val, r.Err
	}

	return m.EvalVal, m.EvalErr
}

func (m *MockCache) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.CloseCalls++

	return m.CloseErr
}

// Compile-time interface check.
var _ ICache = (*MockCache)(nil)
