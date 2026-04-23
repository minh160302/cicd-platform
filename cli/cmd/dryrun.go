/*
Copyright © 2026 Minh Nguyen minh160302@gmail.com
*/
package cmd

import (
	"cicd/cli/internal/api"
	"cicd/cli/internal/model"
	"cicd/cli/internal/utils"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

// dryrunCmd represents the dryrun command
var dryrunCmd = &cobra.Command{
	Use:   "dryrun",
	Short: "Run all dry-run related tasks.",
	Long:  `The dryrun sub-command takes as input a file path and checks the validity of the configuration file, if valid then prints out the order of execution showing stages and their jobs e.g.,`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var err error

		err = parseDryrunArguments(args)
		if err != nil {
			utils.FailedStdOutput(fmt.Sprintf("dryrun command failed: %s", err.Error()))
			return
		}

		err = runDryrunArguments()
		if err != nil {
			utils.FailedStdOutput(fmt.Sprintf("dryrun command failed: %s", err.Error()))
			return
		}
	},
}

func init() {
	rootCmd.AddCommand(dryrunCmd)
}

// Parse input arguments into parameters.
func parseDryrunArguments(args []string) error {
	path = strings.TrimSpace(args[0])
	lastPart := filepath.Base(path)

	if utils.FolderExists(path) {
		return fmt.Errorf("the input file %s is not a file", path)
	}

	if !strings.HasSuffix(lastPart, ".yml") && !strings.HasSuffix(lastPart, ".yaml") {
		return fmt.Errorf("the input file %s is not a YAML file", path)
	}

	if !utils.FileExists(path) {
		return fmt.Errorf("file %s does not exist", path)
	}

	return nil
}

// dry-run related tasks
// nolint:funlen
func runDryrunArguments() error {
	cfg, err := utils.ParseFile(path)
	if err != nil {
		return fmt.Errorf("parse yaml error: %v", err)
	}

	err = verifyConfiguration(path, cfg)
	if err != nil {
		return fmt.Errorf("verify configuration error: %v", err)
	}

	repository, branch, commit, err = getRepoAndBranch()
	if err != nil {
		return err
	}

	pipelineDefs := make([]model.GetV0DryrunRequestBody, 0)
	visited := make(map[string]bool)
	repositoryCacheMap := make(map[string]bool)
	repositoryParentsMap := make(map[string][]string)

	if err = gatherAllPipelineDefs(
		cfg,
		repository, branch, commit,
		&pipelineDefs,
		visited,
		repositoryCacheMap,
		repositoryParentsMap,
	); err != nil {
		return err
	}

	log.Println("pipelineDefs length", len(pipelineDefs))

	executionPlan, err := prepareExecutionPlan(pipelineDefs)
	if err != nil {
		return err
	}

	// Plan repository caching strategy
	planMultiRepositoryCachingStrategy(repositoryCacheMap, repositoryParentsMap)

	var output []string

	for _, parallelReqs := range executionPlan {
		var wg sync.WaitGroup

		errs := make(chan error, len(parallelReqs))
		parallelOutput := make([]string, 0)

		mu := sync.Mutex{}

		for _, requestBody := range parallelReqs {
			wg.Add(1)

			go func(body model.GetV0DryrunRequestBody) {
				defer wg.Done()

				byteResponse, err := api.CallAPI(http.MethodGet, "/v0/dryrun", body)
				if err != nil {
					errs <- err
					return
				}

				response, err := api.ParseResponse[model.ExecutionOrder](byteResponse)
				if err != nil {
					errs <- err
					return
				}

				mu.Lock()

				useCache := repositoryCacheMap[computeExecutionGraphKey(body.Repository, body.Branch, body.Pipeline.Name)]
				parallelOutput = append(parallelOutput, printOrder(body.Repository, body.Branch, response, useCache))
				mu.Unlock()
			}(requestBody)
		}

		wg.Wait()
		close(errs)

		err := utils.AggregateErrors(errs, "failed dryrun pipeline")
		if err != nil {
			return err
		}

		output = append(output, strings.Join(parallelOutput, "|||"))
	}

	fmt.Println(strings.Join(output, "--------------------"))

	return nil
}

// Plan a multi-repository action caching strategy.
//
// By default, all actions should be cached to optimize runtime.
// If a specific repository changes, disable cache of this repo and all repositories that depends on it.
// Example
// t -> t1
//
//	└──> t2
//	   ├──> t3
//	   │    └──> t5
//	   └──> t4
//
// If t2 changes, cache t3, t4, t5 and re-run t2 -> t1 -> t
// @params repositoryCacheMap 	map[string]bool 	: Whether a repository (K) should use cache (V)
// @params repositoryParentsMap map[string][]string	: Map a child repository (K) to its parents (V)
func planMultiRepositoryCachingStrategy(repositoryCacheMap map[string]bool, repositoryParentsMap map[string][]string) {
	visited := make(map[string]bool)
	queue := make([]string, 0)

	for childKey, useCache := range repositoryCacheMap {
		if !useCache {
			queue = append(queue, childKey)
			visited[childKey] = true
		}
	}

	for len(queue) > 0 {
		head := queue[0]
		queue = queue[1:]

		for _, parentKey := range repositoryParentsMap[head] {
			if _, exists := visited[parentKey]; exists {
				continue
			}

			visited[parentKey] = true
			repositoryCacheMap[parentKey] = false
			queue = append(queue, parentKey)
		}
	}
}

//nolint:funlen
func printOrder(repository, branch string, order model.ExecutionOrder, useCache bool) string {
	var sb strings.Builder

	pname := fmt.Sprintf("%s -> %s -> %s", strings.TrimSpace(repository), strings.TrimSpace(branch), strings.TrimSpace(order.Pipeline.Name))

	sb.WriteString("\n")
	sb.WriteString(color.RedString("Use action cache: %t", useCache))
	sb.WriteString("\n")
	sb.WriteString(color.CyanString("╔══"))

	for range len(pname) {
		sb.WriteString(color.CyanString("═"))
	}

	sb.WriteString(color.CyanString("══╗\n"))
	sb.WriteString(color.CyanString("║  "))
	sb.WriteString(color.YellowString(pname))
	sb.WriteString(color.CyanString("  ║\n"))
	sb.WriteString(color.CyanString("╚══"))

	for range len(pname) {
		sb.WriteString(color.CyanString("═"))
	}

	sb.WriteString(color.CyanString("══╝\n"))

	for _, stage := range order.Stages {
		sb.WriteString("\n")
		sb.WriteString(color.WhiteString("Stage: "))
		sb.WriteString(color.MagentaString("%s\n", stage.Name))

		for i, cluster := range stage.Clusters {
			if len(cluster) == 0 {
				continue
			}

			for lvl, level := range cluster {
				// Print jobs in this level (they run in parallel)
				if len(level) > 1 {
					// Multiple parallel jobs: show with comma separation
					sb.WriteString(color.WhiteString("["))

					for k, job := range level {
						sb.WriteString(color.WhiteString("%s", job.Name))

						if k < len(level)-1 {
							sb.WriteString(color.WhiteString(", "))
						}
					}

					sb.WriteString(color.WhiteString("]"))
				} else if len(level) == 1 {
					// Single job
					sb.WriteString(color.WhiteString("%s", level[0].Name))
				}

				// Arrow to next level (if not last level)
				if lvl < len(cluster)-1 {
					sb.WriteString(color.BlueString(" → "))
				}
			}

			sb.WriteString("\n")

			// Separator between clusters
			if i < len(stage.Clusters)-1 {
				sb.WriteString(color.GreenString("│\n"))
			}
		}
	}

	sb.WriteString("\n")

	return sb.String()
}

// getRepoAndBranch returns the GitHub repository URL, current branch,
// and current commit SHA for the git repo in the current working directory.
func getRepoAndBranch() (repo string, branch string, commitSHA string, err error) {
	repo, err = runGit("config", "--get", "remote.origin.url")
	if err != nil {
		return "", "", "", fmt.Errorf("failed to get remote origin URL: %w", err)
	}

	repo = normalizeGitURL(repo)

	branch, err = runGit("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", "", "", fmt.Errorf("failed to get current branch: %w", err)
	}

	commitSHA, err = runGit("rev-parse", "HEAD")
	if err != nil {
		return "", "", "", fmt.Errorf("failed to get commit SHA: %w", err)
	}

	return repo, branch, commitSHA, nil
}

func runGit(args ...string) (string, error) {
	cmd := exec.Command("git", args...)

	out, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(out)), nil
}

func normalizeGitURL(raw string) string {
	raw = strings.TrimSuffix(strings.TrimSpace(raw), ".git")
	if strings.HasPrefix(raw, "git@github.com:") {
		raw = strings.Replace(raw, "git@github.com:", "github.com/", 1)
	}

	raw = strings.TrimPrefix(raw, "https://")
	raw = strings.TrimPrefix(raw, "http://")

	return raw
}
