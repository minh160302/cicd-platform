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
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	pipelineName      string
	pipelineFile      string
	repository        string
	branch            string
	commit            string
	cicdConfiguration *model.CICDConfig
)

// runCmd represents the run command
var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Execute the CI/CD pipeline",
	Long:  `The run sub-command groups together all the tasks related to executing a pipeline with the given parameters.`,
	PreRunE: func(cmd *cobra.Command, args []string) error {
		nameSet := pipelineName != ""
		fileSet := pipelineFile != ""

		if !nameSet && !fileSet {
			return fmt.Errorf("%s", color.RedString("either --name or --file must be specified"))
		}

		if nameSet && fileSet {
			return fmt.Errorf("%s", color.RedString("--name and --file are mutually exclusive; specify only one"))
		}

		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		var err error

		err = validateRunArguments()
		if err != nil {
			utils.FailedStdOutput(fmt.Sprintf("run command failed: %s", err.Error()))
			return
		}

		err = runRunArguments()
		if err != nil {
			utils.FailedStdOutput(fmt.Sprintf("run command failed: %s", err.Error()))
			return
		}
	},
}

func init() {
	rootCmd.AddCommand(runCmd)

	// Required (mutually exclusive): --name or --file
	runCmd.Flags().StringVar(&pipelineName, "name", "", "Name of the pipeline to run (defined in .pipelines/*.yaml)")
	runCmd.Flags().StringVar(&pipelineFile, "file", "", "Path to the pipeline configuration file")

	// Optional flags
	runCmd.Flags().StringVar(&branch, "branch", "main", "Git branch to use for pipeline files")
	runCmd.Flags().StringVar(&commit, "commit", "latest", "Git commit SHA to use (defaults to latest on branch)")

	// Mark name and file as mutually exclusive
	runCmd.MarkFlagsMutuallyExclusive("name", "file")
}

// Validate command input
func validateRunArguments() error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("error getting current directory: %w", err)
	}

	if pipelineName != "" {
		cicdConfiguration, repository, err = findPipelineByName(cwd, pipelineName)
		if err != nil {
			return err
		}
	} else {
		cicdConfiguration, repository, err = loadPipelineFromFile(pipelineFile)
		if err != nil {
			return err
		}
	}

	fmt.Printf("Executing pipeline %s on repository %s\n", cicdConfiguration.Pipeline.Value.Name.Value, repository)

	return nil
}

// run related tasks
// nolint:funlen
func runRunArguments() error {
	pipelineDefs := make([]model.GetV0DryrunRequestBody, 0)
	visited := make(map[string]bool)
	repositoryCacheMap := make(map[string]bool)
	repositoryParentsMap := make(map[string][]string)

	repository, branch, commit, err := getRepoAndBranch()
	if err != nil {
		return fmt.Errorf("error getting repository and branch: %w", err)
	}

	if err := gatherAllPipelineDefs(
		cicdConfiguration,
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

	for _, parallelReqs := range executionPlan {
		log.Printf("Count pipelines run in parallel: %d", len(parallelReqs))

		var wg sync.WaitGroup

		errs := make(chan error, len(parallelReqs))

		for _, runConfiguration := range parallelReqs {
			wg.Add(1)

			go func(body model.GetV0DryrunRequestBody) {
				defer wg.Done()

				executionKey := computeExecutionGraphKey(body.Repository, body.Branch, body.Pipeline.Name)
				utils.InfoStdOutput(fmt.Sprintf("Running pipeline %s ...", executionKey))

				useCache := repositoryCacheMap[executionKey]

				requestBody := model.PostV0RunRequestBody{
					Configuration: body,
					Repository:    body.Repository,
					Branch:        body.Branch,
					Commit:        body.Commit,
				}

				byteResponse, err := api.CallAPI(http.MethodPost, fmt.Sprintf("/%s/run?useCache=%t", body.APIVersion, useCache), requestBody)
				if err != nil {
					errs <- err
					return
				}

				response, err := api.ParseResponse[model.PostV0RunResponse](byteResponse)
				if err != nil {
					errs <- err
					return
				}

				utils.SuccessStdOutput(fmt.Sprintf("%s - pipeline %s", response.Message, executionKey))
			}(runConfiguration)
		}

		wg.Wait()
		close(errs)

		err := utils.AggregateErrors(errs, "failed run pipeline")
		if err != nil {
			return err
		}
	}

	return nil
}

// Find pipeline with the matching name in one of the
// YAML configuration files under the folder .pipelines
func findPipelineByName(cwd, name string) (*model.CICDConfig, string, error) {
	pipelinesDir := filepath.Join(cwd, ".pipelines")

	if _, err := os.Stat(pipelinesDir); os.IsNotExist(err) {
		return nil, "", fmt.Errorf(".pipelines directory not found in %s", cwd)
	}

	repo, err := detectRepository(cwd)
	if err != nil {
		return nil, "", fmt.Errorf("error detecting repository: %w", err)
	}

	var (
		foundConfig *model.CICDConfig
		foundFile   string
	)

	err = filepath.Walk(pipelinesDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		ext := filepath.Ext(path)
		if ext != ".yaml" && ext != ".yml" {
			return nil
		}

		config, _, err := loadPipelineFromFile(path)
		if err != nil {
			return nil // Skip files that can't be parsed
		}

		if config.Pipeline.Value.Name.Value == name {
			if foundConfig != nil {
				return fmt.Errorf("duplicate pipeline name '%s' found in %s and %s", name, foundFile, path)
			}

			foundConfig = config
			foundFile = path
		}

		return nil
	})
	if err != nil {
		return nil, "", fmt.Errorf("error searching for pipeline: %w", err)
	}

	if foundConfig == nil {
		return nil, "", fmt.Errorf("pipeline '%s' not found in .pipelines directory", name)
	}

	return foundConfig, repo, nil
}

// Load pipeline configuration from the given filename
func loadPipelineFromFile(filename string) (*model.CICDConfig, string, error) {
	cfg, err := utils.ParseFile(filename)
	if err != nil {
		return nil, "", fmt.Errorf("parse yaml error: %v", err)
	}

	cwd := filepath.Dir(filename)
	// Walk up to find repository root (in case file is in .pipelines subdirectory)
	for {
		repo, err := detectRepository(cwd)
		if err == nil {
			fmt.Printf("Repository: %s\n", repo)
			return cfg, repo, nil
		}

		parent := filepath.Dir(cwd)
		if parent == cwd {
			break
		}

		cwd = parent
	}

	return nil, "", fmt.Errorf("could not detect repository for file: %s", filename)
}

// Detect whether the current dir belongs to any GitHub repository
func detectRepository(dir string) (string, error) {
	gitDir := filepath.Join(dir, ".git")

	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		return "", fmt.Errorf(".git directory not found in %s", dir)
	}

	configPath := filepath.Join(gitDir, "config")

	data, err := os.ReadFile(configPath)
	if err != nil {
		return "", fmt.Errorf("error reading git config: %w", err)
	}

	// Parse remote origin URL from git config
	lines := strings.Split(string(data), "\n")
	inOrigin := false

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == `[remote "origin"]` {
			inOrigin = true
			continue
		}

		if inOrigin && strings.HasPrefix(line, "[") {
			break
		}

		if inOrigin && strings.HasPrefix(line, "url = ") {
			url := strings.TrimPrefix(line, "url = ")
			return parseRepoFromURL(url), nil
		}
	}

	return "", fmt.Errorf("could not find remote origin in git config")
}

// Parse the repository name from URL
func parseRepoFromURL(url string) string {
	// Handle SSH format: git@github.com:owner/repo.git
	if after, ok := strings.CutPrefix(url, "git@"); ok {
		url = after
		url = strings.Replace(url, ":", "/", 1)
	}

	// Handle HTTPS format: https://github.com/owner/repo.git
	url = strings.TrimPrefix(url, "https://")
	url = strings.TrimPrefix(url, "http://")

	// Remove .git suffix
	url = strings.TrimSuffix(url, ".git")

	return url
}
