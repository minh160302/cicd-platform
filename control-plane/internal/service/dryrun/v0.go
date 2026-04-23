package dryrun

import (
	"cicd/control-plane/internal/models"
	"maps"
	"slices"
)

var _ Dryrun = (*DryrunV0Impl)(nil)

type DryrunV0Impl struct {
}

func (d *DryrunV0Impl) GetExecutionOrder(body models.RunConfiguration) (*models.ExecutionOrder, error) {
	executionOrder := models.ExecutionOrder{
		Pipeline: body.Pipeline,
		Stages:   make([]models.StageExecutionOrder, len(body.Stages)),
	}

	for index, stage := range body.Stages {
		stageExecutionOrder := models.StageExecutionOrder{
			Name: stage.Name,
		}

		clusters := union(stage.Jobs)

		err := stageExecutionOrder.ComputeExecutionOrder(clusters)
		if err != nil {
			return nil, err
		}

		executionOrder.Stages[index] = stageExecutionOrder
	}

	return &executionOrder, nil
}

// Group jobs into clusters of related jobs
// Union-Find Algorithm
// Merge parent logic:
// - Prefer root without Needs, else lexicographical
func union(jobs []models.Job) [][]models.Job {
	parent := make(map[string]models.Job)
	for _, job := range jobs {
		parent[job.Name] = job
	}

	for _, job := range jobs {
		if job.Needs == nil {
			continue
		}

		for _, needsJob := range *job.Needs {
			if _, ok := parent[needsJob]; !ok {
				continue
			}

			p1 := find(job.Name, parent)
			p2 := find(needsJob, parent)

			if p1.Name == p2.Name {
				continue
			}

			// Merge
			if p1.Needs == nil && p2.Needs != nil {
				parent[p2.Name] = p1
			} else if p2.Needs == nil && p1.Needs != nil {
				parent[p1.Name] = p2
			} else if p1.Name < p2.Name {
				parent[p2.Name] = p1
			} else {
				parent[p1.Name] = p2
			}
		}
	}

	clusterMapping := make(map[string][]models.Job)

	for _, job := range jobs {
		rootNode := find(job.Name, parent)
		clusterMapping[rootNode.Name] = append(clusterMapping[rootNode.Name], job)
	}

	return slices.Collect(maps.Values(clusterMapping))
}

func find(jobName string, parent map[string]models.Job) models.Job {
	if jobName != parent[jobName].Name {
		parent[jobName] = find(parent[jobName].Name, parent)
	}

	return parent[jobName]
}
