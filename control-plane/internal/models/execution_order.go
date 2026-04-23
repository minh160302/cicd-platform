package models

import (
	"fmt"
)

type ExecutionOrder struct {
	Pipeline Pipeline              `json:"pipeline"`
	Stages   []StageExecutionOrder `json:"stages"`
}

type StageExecutionOrder struct {
	Name     string    `json:"name"`
	Clusters [][][]Job `json:"clusters"`
}

// Compute the execution of jobs for a current stage
func (s *StageExecutionOrder) ComputeExecutionOrder(clusters [][]Job) error {
	s.Clusters = make([][][]Job, len(clusters))

	for i, cluster := range clusters {
		order, err := arrangeClusterOrder(cluster)
		if err != nil {
			return err
		}

		s.Clusters[i] = order
	}

	return nil
}

// Transform [j1,j2,j3,j4] to  [[j1], [j2, j4], [j3]]
// j1 → j2 → j3
//
//	↘ j4 ↗
func arrangeClusterOrder(jobs []Job) ([][]Job, error) {
	jobMap := make(map[string]Job)
	graph := make(map[string][]string)
	indegrees := make(map[string]int)

	// Build graph
	for _, job := range jobs {
		jobMap[job.Name] = job

		indegrees[job.Name] = 0
		if job.Needs != nil {
			for _, need := range *job.Needs {
				indegrees[job.Name]++
				graph[need] = append(graph[need], job.Name)
			}
		}
	}

	// Find root
	var root string

	rootCount := 0

	for name, deg := range indegrees {
		if deg == 0 {
			root = name
			rootCount++
		}
	}

	if rootCount != 1 {
		return nil, fmt.Errorf("invalid number of cluster roots: %d", rootCount)
	}

	// Traverse graph
	var clusterOrder [][]Job

	visited := make(map[string]bool)
	visited[root] = true
	levelOrderTraversal(jobMap, graph, visited, &clusterOrder, root, 0)

	return clusterOrder, nil
}

// Level order traversal to group jobs in one cluster by level
func levelOrderTraversal(jobMap map[string]Job, graph map[string][]string, visited map[string]bool, levelOrder *[][]Job, root string, level int) {
	if level == len(*levelOrder) {
		*levelOrder = append(*levelOrder, make([]Job, 0))
	}

	(*levelOrder)[level] = append((*levelOrder)[level], jobMap[root])

	for _, child := range graph[root] {
		if !visited[child] {
			visited[child] = true
			levelOrderTraversal(jobMap, graph, visited, levelOrder, child, level+1)
		}
	}
}
