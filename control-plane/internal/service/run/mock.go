package run

import (
	"cicd/control-plane/internal/infra/runner_pool"
	"cicd/control-plane/internal/models"
)

// v0
type MockRunV0 struct {
	Err error
}

func (m *MockRunV0) Run(configuration *models.ExecutionOrder, repository, branch, commit string, _ bool) error {
	return m.Err
}

// v1
type MockRunV1 struct {
	RunnerPool runner_pool.MockRunnerPool
	Err        error
}

func (m *MockRunV1) Run(configuration *models.ExecutionOrder, repository, branch, commit string, _ bool) error {
	return m.Err
}

// v2
type MockRunV2 struct {
	Err error
}

func (m *MockRunV2) Run(configuration *models.ExecutionOrder, repository, branch, commit string, _ bool) error {
	return m.Err
}

// v3
type MockRunV3 struct {
	Err error
}

func (m *MockRunV3) Run(configuration *models.ExecutionOrder, repository, branch, commit string, _ bool) error {
	return m.Err
}
