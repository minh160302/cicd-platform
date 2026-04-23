package config

import "time"

const (
	// A worker will be deleted if it stays idle for longer than RUNNER_POOL_IDLE_TTL
	RUNNER_POOL_IDLE_TTL = 5 * time.Minute

	// A background job runs every RUNNER_POOL_REAP_INTERVAL to delete idle workers
	RUNNER_POOL_REAP_INTERVAL = 1 * time.Minute

	// Maximum number of workers can stay in the system at a given time
	// Mainly to avoid exploding my local machine during development
	RUNNER_POOL_MAX_WORKERS = 10

	// Default Kubernetes namespace
	DefaultNamespace = "default"

	MaxKubernetesLabelLength = 63

	// CI/CD Worker image versions
	WorkerImage = "minh160302/cicd-worker:latest"
	WorkerImageV2 = "minh160302/cicd-worker:v2"
	WorkerImageV3 = "minh160302/cicd-worker:v3"
	WorkerImageV5 = "minh160302/cicd-worker:v5"
)
