package runner

import "cicd/control-plane/internal/models"

type IRunner interface {
	// Prepare a job runner, returns runner id
	Create() (string, error)

	// Delete runner with the given runner identifier
	Delete(workerId string) error

	// Read logs of the given identifier
	ReadLogs(workerId string) error

	// Run the given container given the identifier
	Run(workerId string, job models.Job, repository, branch, commit, pipelineName, stageName string) error

	// Wait for runner to complete, used for asynchronous execution
	WaitForCompletion(workerId string) error
}
