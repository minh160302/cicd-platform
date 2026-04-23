package run

import "cicd/control-plane/internal/models"

type IRunService interface {
	Run(configuration *models.ExecutionOrder, repository, branch, commit string, useCache bool) error
}
