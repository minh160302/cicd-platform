package runner

import (
	"cicd/control-plane/internal/models"
	"encoding/json"
	"fmt"
)

type WorkerPayload struct {
	Repository    string           `json:"repository"`
	Branch        string           `json:"branch"`
	Commit        string           `json:"commit"`
	Configuration WorkerJobPayload `json:"configuration"`
}

type WorkerJobPayload struct {
	Pipeline string                 `json:"pipeline"`
	Stage    string                 `json:"stage"`
	Job      WorkerJobConfiguration `json:"job"`
}

type WorkerJobConfiguration struct {
	Name   string   `json:"name"`
	Image  string   `json:"image"`
	Script []string `json:"script"`
}

// Construct WorkerPayload which serves as the input argument for the cicd-worker container
func constructWorkerPayload(job models.Job, repository, branch, commit, pipelineName, stageName string) (string, error) {
	workerPayload := WorkerPayload{
		Repository: repository,
		Branch:     branch,
		Commit:     commit,
		Configuration: WorkerJobPayload{
			Pipeline: pipelineName,
			Stage:    stageName,
			Job: WorkerJobConfiguration{
				Name:   job.Name,
				Image:  job.Image,
				Script: job.Script,
			},
		},
	}

	payloadJSON, err := json.Marshal(workerPayload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal worker payload: %w", err)
	}

	return string(payloadJSON), nil
}

type WorkerEnv struct {
	GithubToken string
	MinioUrl    string
}

// Parse env vars of the cicd-worker container
func parseWorkerEnvVars(env WorkerEnv) ([]string, error) {
	if env.GithubToken == "" {
		return nil, fmt.Errorf("worker needs GitHub token")
	}

	envVars := make([]string, 0)
	envVars = append(envVars, fmt.Sprintf("GITHUB_TOKEN=%s", env.GithubToken))

	return envVars, nil
}
