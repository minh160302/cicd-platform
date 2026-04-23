package dryrun

import "cicd/control-plane/internal/models"

// Mock for DryrunV0
type MockDryrunV0 struct {
	Err error
}

func (m *MockDryrunV0) GetExecutionOrder(body models.RunConfiguration) (*models.ExecutionOrder, error) {
	return nil, m.Err
}
