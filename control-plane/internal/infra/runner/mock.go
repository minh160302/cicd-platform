package runner

import "cicd/control-plane/internal/models"

type MockRunner struct {
	CreateFunc            func() (string, error)
	DeleteFunc            func(workerId string) error
	ReadLogsFunc          func(workerId string) error
	RunFunc               func(workerId string, job models.Job, repository, branch, commit, pipelineName, stageName string) error
	WaitForCompletionFunc func(workerId string) error
}

func (m *MockRunner) Create() (string, error) {
	return m.CreateFunc()
}

func (m *MockRunner) Delete(workerId string) error {
	return m.DeleteFunc(workerId)
}

func (m *MockRunner) ReadLogs(workerId string) error {
	return m.ReadLogsFunc(workerId)
}

func (m *MockRunner) Run(workerId string, job models.Job, repository, branch, commit, pipelineName, stageName string) error {
	return m.RunFunc(workerId, job, repository, branch, commit, pipelineName, stageName)
}

func (m *MockRunner) WaitForCompletion(workerId string) error {
	return m.WaitForCompletionFunc(workerId)
}
