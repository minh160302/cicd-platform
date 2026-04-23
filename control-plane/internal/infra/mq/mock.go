package mq

import "sync"

type MockQueue struct {
	mu sync.Mutex

	// Return values
	DeclareQueueErr error
	PublishErr      error
	CloseErr        error

	// Call tracking
	DeclareQueueCalls []string
	PublishCalls      []struct {
		Queue   string
		Message *Message
	}
	CloseCalled bool
}

func NewMockQueue() *MockQueue {
	return &MockQueue{}
}

func (m *MockQueue) DeclareQueue(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.DeclareQueueCalls = append(m.DeclareQueueCalls, name)

	return m.DeclareQueueErr
}

func (m *MockQueue) Publish(queue string, msg *Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.PublishCalls = append(m.PublishCalls, struct {
		Queue   string
		Message *Message
	}{Queue: queue, Message: msg})

	return m.PublishErr
}

func (m *MockQueue) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.CloseCalled = true

	return m.CloseErr
}

// Helper methods

func (m *MockQueue) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.DeclareQueueCalls = nil
	m.PublishCalls = nil
	m.CloseCalled = false
	m.DeclareQueueErr = nil
	m.PublishErr = nil
	m.CloseErr = nil
}

func (m *MockQueue) PublishCallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	return len(m.PublishCalls)
}

func (m *MockQueue) DeclareQueueCallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	return len(m.DeclareQueueCalls)
}
