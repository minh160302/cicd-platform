package dryrun

import "cicd/control-plane/internal/models"

type Dryrun interface {
	GetExecutionOrder(body models.RunConfiguration) (*models.ExecutionOrder, error)
}
