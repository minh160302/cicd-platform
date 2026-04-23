package cmd

import (
	"cicd/cli/internal/api"
	"cicd/cli/internal/github"
	"cicd/cli/internal/model"
	"fmt"
	"maps"
	"net/http"
	"os"
	"slices"
)

var (
	ghImpl = github.GitHubImpl{
		GitHubToken: os.Getenv("GITHUB_TOKEN"),
	}
)

func gatherAllPipelineDefs(
	cfg *model.CICDConfig,
	repository, branch, commit string,
	pipelineDefs *[]model.GetV0DryrunRequestBody,
	visited map[string]bool,
	repositoryCacheMap map[string]bool,
	repositoryParentsMap map[string][]string,
) error {
	// Handle single pipeline
	var requestBody model.GetV0DryrunRequestBody
	requestBody.Transform(cfg, repository, branch, commit)

	*pipelineDefs = append(*pipelineDefs, requestBody)

	key := computeExecutionGraphKey(repository, branch, cfg.Pipeline.Value.Name.Value)

	visited[key] = true
	if _, exists := repositoryParentsMap[key]; !exists {
		repositoryParentsMap[key] = make([]string, 0)
	}

	// Bypass cache if the commit is outdated
	isLatestCommit, err := isLatestCommitSha(repository, branch, commit, cfg.Pipeline.Value.Name.Value)
	if err != nil {
		return err
	}

	repositoryCacheMap[key] = isLatestCommit

	// Recursive on child pipelines
	// TODO: Move this logic to the control-plane
	for _, triggerItem := range cfg.Trigger.Value {
		childConfigs, commitSHA, err := ghImpl.FetchCICDConfig(triggerItem.Url.Value, triggerItem.Branch.Value, triggerItem.Pipelines.Value)
		if err != nil {
			return err
		}

		for _, childCicdConfig := range childConfigs {
			childKey := computeExecutionGraphKey(triggerItem.Url.Value, triggerItem.Branch.Value, childCicdConfig.Pipeline.Value.Name.Value)

			// Need to know parents of a repository so we can traverse
			// the multirepos dependency graph backwards
			if _, exists := repositoryParentsMap[childKey]; !exists {
				repositoryParentsMap[childKey] = make([]string, 0)
			}

			repositoryParentsMap[childKey] = append(repositoryParentsMap[childKey], key)

			if visited[childKey] {
				continue
			}

			if err := gatherAllPipelineDefs(childCicdConfig,
				triggerItem.Url.Value, triggerItem.Branch.Value, commitSHA,
				pipelineDefs,
				visited,
				repositoryCacheMap,
				repositoryParentsMap,
			); err != nil {
				return err
			}
		}
	}

	return nil
}

// Check cyclic dependency for multi-repository pipelines
// And prepare multi-repository execution plan
// Reverse execution plan so that we build pipelines bottom up
func prepareExecutionPlan(pipelineDefs []model.GetV0DryrunRequestBody) ([][]model.GetV0DryrunRequestBody, error) {
	graph := make(map[string]model.GetV0DryrunRequestBody)
	indegrees := make(map[string]int)

	// build
	for _, def := range pipelineDefs {
		key := computeExecutionGraphKey(def.Repository, def.Branch, def.Pipeline.Name)
		graph[key] = def
		indegrees[key] = 0
	}

	for _, def := range pipelineDefs {
		parentKey := computeExecutionGraphKey(def.Repository, def.Branch, def.Pipeline.Name)

		parent := graph[parentKey]
		for _, triggerItem := range parent.Trigger {
			for _, pipelineName := range triggerItem.Pipelines {
				childKey := computeExecutionGraphKey(triggerItem.Url, triggerItem.Branch, pipelineName)
				indegrees[childKey] += 1
			}
		}
	}

	// kahn
	topologicalOrder := make([][]model.GetV0DryrunRequestBody, 0)

	for len(indegrees) > 0 {
		hasCycle := true
		roots := make([]model.GetV0DryrunRequestBody, 0)

		for k, v := range maps.Clone(indegrees) {
			if v == 0 {
				hasCycle = false

				roots = append(roots, graph[k])
				for _, triggerItem := range graph[k].Trigger {
					for _, pipelineName := range triggerItem.Pipelines {
						childKey := computeExecutionGraphKey(triggerItem.Url, triggerItem.Branch, pipelineName)
						indegrees[childKey] -= 1
					}
				}

				delete(indegrees, k)
			}
		}

		if hasCycle {
			return nil, fmt.Errorf("multi-repository cycle detected")
		}

		topologicalOrder = append(topologicalOrder, roots)
	}

	slices.Reverse(topologicalOrder)

	return topologicalOrder, nil
}

func computeExecutionGraphKey(repository, branch, pipeline string) string {
	return fmt.Sprintf("%s.%s.%s", repository, branch, pipeline)
}

func isLatestCommitSha(repository, branch, commit, pipeline string) (bool, error) {
	byteResponse, err := api.CallAPI(http.MethodPost, "/v0/cache/verify", model.CacheVerifyRequestBody{
		Repository: repository,
		Branch:     branch,
		Commit:     commit,
		Pipeline:   pipeline,
	})
	if err != nil {
		return false, err
	}

	response, err := api.ParseResponse[model.CacheVerifyResponse](byteResponse)
	if err != nil {
		return false, err
	}

	return response.IsLatest, nil
}
