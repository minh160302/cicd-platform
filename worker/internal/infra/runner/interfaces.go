package runner

import "cicd/worker/internal/models"

type IRunner interface {
	// Prepare a job runner, returns runner id
	Create(repoDir string, payload models.WorkerPayload) (string, error)

	// Delete runner with the given runner identifier
	Delete(containerId, repoDir string) error

	// Read logs of the given identifier
	ReadLogs(containerId string, payload models.WorkerPayload) error

	// Run the given container given the identifier
	Run(containerId string, payload models.WorkerPayload) error
}
