/*
Copyright © 2026 Minh Nguyen minh160302@gmail.com
*/
package cmd

import (
	"cicd/cli/internal/config"
	"cicd/cli/internal/model"
	"cicd/cli/internal/utils"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/spf13/cobra"
)

// verifyCmd represents the verify command
var verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Verify CI/CD configuration file",
	Long: `The verify sub-command is responsible for all verification tasks around the CI/CD configuration file.
	Works for both file and folder input`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var err error

		err = parseVerifyArguments(args)
		if err != nil {
			utils.FailedStdOutput(err.Error())
			return
		}

		err = runVerifyArguments()
		if err != nil {
			utils.FailedStdOutput(err.Error())
			return
		}
	},
}

func init() {
	rootCmd.AddCommand(verifyCmd)
}

// Parse input arguments into parameters.
func parseVerifyArguments(args []string) error {
	path = strings.TrimSpace(args[0])
	parts := strings.Split(path, "/")
	lastPart := parts[len(parts)-1]

	if utils.FolderExists(path) {
		isFolder = true
	} else {
		isFolder = false

		if !strings.HasSuffix(lastPart, ".yml") && !strings.HasSuffix(lastPart, ".yaml") {
			return fmt.Errorf("the input file %s is not a YAML file", path)
		} else {
			if !utils.FileExists(path) {
				return fmt.Errorf("file %s does not exist", path)
			}
		}
	}

	return nil
}

// Execute the command.
func runVerifyArguments() error {
	if isFolder {
		entries, err := os.ReadDir(path)
		if err != nil {
			return fmt.Errorf("error reading directory: %v", err)
		}

		var (
			wg     sync.WaitGroup
			errsMu sync.Mutex
			errs   []string
		)

		for _, e := range entries {
			if !e.IsDir() && (strings.HasSuffix(e.Name(), ".yaml") || strings.HasSuffix(e.Name(), ".yml")) {
				wg.Add(1)

				go func(filename string) {
					defer wg.Done()

					err = runArgumentsPerFile(filename)
					if err != nil {
						errsMu.Lock()

						errs = append(errs, err.Error())

						errsMu.Unlock()

						return
					} else {
						utils.SuccessStdOutput(fmt.Sprintf("configuration file %s is correct", filename))
					}
				}(filepath.Join(path, e.Name()))
			}
		}

		wg.Wait()

		if len(errs) > 0 {
			return fmt.Errorf("%s", strings.Join(errs, "\n"))
		}
	} else {
		err := runArgumentsPerFile(path)
		if err != nil {
			return err
		}

		utils.SuccessStdOutput(fmt.Sprintf("configuration file %s is correct", path))
	}

	return nil
}

func runArgumentsPerFile(filename string) error {
	cfg, err := utils.ParseFile(filename)
	if err != nil {
		return fmt.Errorf("parse yaml error: %v", err)
	}

	err = verifyConfiguration(filename, cfg)
	if err != nil {
		return fmt.Errorf("verify configuration error: %v", err.Error())
	}

	return nil
}

// verifyConfiguration validates a parsed CI/CD configuration for a given file.
// nolint:funlen
func verifyConfiguration(filename string, cfg *model.CICDConfig) error {
	jobEntriesByStage := make(map[string][]string)

	// apiVersion
	if cfg.APIVersion.Value == "" {
		return fmt.Errorf("%s: API version must be a non-empty string", filename)
	} else if !slices.Contains(config.ALLOWED_API_VERSIONS, cfg.APIVersion.Value) {
		return fmt.Errorf("%s: invalid API version value", utils.FormatYamlLocation(filename, cfg.APIVersion.Location))
	}

	// trigger
	triggerRepoSet := make(map[string]bool)

	for _, triggerItem := range cfg.Trigger.Value {
		if triggerItem.Branch.Value == "" || triggerItem.Url.Value == "" {
			return fmt.Errorf("trigger item field(s) must be non-empty string")
		}

		key := triggerItem.Url.Value + "@" + triggerItem.Branch.Value
		if triggerRepoSet[key] {
			return fmt.Errorf("duplicated multi-repo trigger item")
		}

		triggerRepoSet[key] = true

		pipelineSet := make(map[string]bool)
		for _, p := range triggerItem.Pipelines.Value {
			if pipelineSet[p] {
				return fmt.Errorf("trigger item has duplicated pipelines")
			}

			pipelineSet[p] = true
		}
	}

	// pipeline
	if cfg.Pipeline.Value.Name.Value == "" {
		return fmt.Errorf("%s: pipeline name must be a non-empty string", utils.FormatYamlLocation(filename, cfg.Pipeline.Location))
	}

	// stages
	if len(cfg.Stages.Value) == 0 {
		return fmt.Errorf("stages must be a non-empty array")
	} else {
		if slices.Contains(cfg.Stages.Value, "") {
			return fmt.Errorf("stage name must be a non-empty string")
		}
	}

	// jobs
	for jobName, job := range cfg.Jobs {
		stageName := job.Value.Stage.Value
		if !slices.Contains(cfg.Stages.Value, stageName) {
			return fmt.Errorf("%s: stage name in job `%s` must be defined first", utils.FormatYamlLocation(filename, job.Value.Stage.Location), jobName)
		} else if len(job.Value.Script.Value.Commands) == 0 {
			return fmt.Errorf("%s: job `%s` must have scripts", utils.FormatYamlLocation(filename, job.Value.Stage.Location), jobName)
		} else {
			jobEntriesByStage[stageName] = append(jobEntriesByStage[stageName], jobName)
		}
	}

	// validate whether any stage has no jobs
	for _, stageName := range cfg.Stages.Value {
		if len(jobEntriesByStage[stageName]) == 0 {
			return fmt.Errorf("%s: stage `%s` does not have any jobs", utils.FormatYamlLocation(filename, cfg.Stages.Location), stageName)
		}
	}

	// validate whether the `needs` array contains only jobs in the same stage
	for stageName, jobs := range jobEntriesByStage {
		for _, jobName := range jobs {
			for _, jobDependsOn := range cfg.Jobs[jobName].Value.Needs.Value {
				if jobDependsOn == jobName {
					return fmt.Errorf("%s: job `%s` depends on itself", utils.FormatYamlLocation(filename, cfg.Jobs[jobName].Location), jobName)
				} else if !slices.Contains(jobs, jobDependsOn) {
					return fmt.Errorf("%s: job `%s` does not exist in stage `%s`", utils.FormatYamlLocation(filename, cfg.Jobs[jobName].Location), jobDependsOn, stageName)
				}
			}
		}
	}

	// validate execution order
	for _, stageName := range cfg.Stages.Value {
		err := verifyExecutionOrder(stageName, jobEntriesByStage[stageName], cfg.Jobs)
		if err != nil {
			return err
		}
	}

	return nil
}

// Plan job execution order by stage
func verifyExecutionOrder(stageName string, jobsByStage []string, jobs map[string]model.ConfigurationNode[model.Job]) error {
	indegrees := make(map[string]int)
	childrenMap := make(map[string][]string)

	for _, jobName := range jobsByStage {
		indegrees[jobName] += len(jobs[jobName].Value.Needs.Value)
		for _, parentJobName := range jobs[jobName].Value.Needs.Value {
			childrenMap[parentJobName] = append(childrenMap[parentJobName], jobName)
		}
	}

	for len(indegrees) > 0 {
		hasCycle := true
		keysToBeDeleted := make([]string, 0)

		for key, value := range indegrees {
			if value == 0 {
				hasCycle = false

				for _, childrenKey := range childrenMap[key] {
					indegrees[childrenKey] -= 1
				}

				keysToBeDeleted = append(keysToBeDeleted, key)
			}
		}

		if hasCycle {
			return fmt.Errorf("stage `%s` has cyclical execution order", stageName)
		}

		for _, key := range keysToBeDeleted {
			delete(indegrees, key)
		}
	}

	return nil
}
