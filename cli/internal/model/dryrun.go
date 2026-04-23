package model

import "fmt"

type GetV0DryrunRequestBody struct {
	APIVersion string                              `json:"apiVersion"`
	Pipeline   GetV0DryrunRequestBodyPipeline      `json:"pipeline"`
	Stages     []GetV0DryrunRequestBodyStage       `json:"stages"`
	Trigger    []GetV0DryrunRequestBodyTriggerItem `json:"trigger"`
	Repository string                              `json:"-"`
	Branch     string                              `json:"-"`
	Commit     string                              `json:"-"`
}

type GetV0DryrunRequestBodyTriggerItem struct {
	Url       string   `json:"url"`
	Branch    string   `json:"branch"`
	Pipelines []string `json:"pipelines"`
}

type GetV0DryrunRequestBodyPipeline struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type GetV0DryrunRequestBodyStage struct {
	Name string                      `json:"name"`
	Jobs []GetV0DryrunRequestBodyJob `json:"jobs"`
}

type GetV0DryrunRequestBodyJob struct {
	ID     string
	Name   string   `json:"name"`
	Image  string   `json:"image"`
	Script []string `json:"script"`
	Needs  []string `json:"needs,omitempty"`
}

// Transform *model.CICDConfig data into the current GetV0DryrunRequestBody.
func (body *GetV0DryrunRequestBody) Transform(cfg *CICDConfig, repository, branch, commit string) {
	if cfg == nil {
		return
	}

	jobsPerStage := make(map[string][]Job)

	for _, job := range cfg.Jobs {
		stageName := job.Value.Stage.Value
		jobsPerStage[stageName] = append(jobsPerStage[stageName], job.Value)
	}

	body.APIVersion = cfg.APIVersion.Value
	body.Pipeline.Name = cfg.Pipeline.Value.Name.Value
	body.Pipeline.Description = cfg.Pipeline.Value.Description.Value
	body.Repository = repository
	body.Branch = branch
	body.Commit = commit

	for _, stageName := range cfg.Stages.Value {
		var stageRequestBody GetV0DryrunRequestBodyStage
		stageRequestBody.Transform(repository, cfg.Pipeline.Value.Name.Value, stageName, jobsPerStage[stageName])
		body.Stages = append(body.Stages, stageRequestBody)
	}

	for _, item := range cfg.Trigger.Value {
		body.Trigger = append(body.Trigger, GetV0DryrunRequestBodyTriggerItem{
			Url:       item.Url.Value,
			Branch:    item.Branch.Value,
			Pipelines: item.Pipelines.Value,
		})
	}
}

// Transform into the current Stage struct.
func (s *GetV0DryrunRequestBodyStage) Transform(repository, pipelineName, stageName string, jobs []Job) {
	s.Name = stageName
	s.Jobs = make([]GetV0DryrunRequestBodyJob, len(jobs))

	for index, job := range jobs {
		s.Jobs[index].ID = fmt.Sprintf("%s_%s_%s_%s", repository, pipelineName, stageName, job.Name)
		s.Jobs[index].Name = job.Name
		s.Jobs[index].Image = job.Image.Value
		s.Jobs[index].Needs = job.Needs.Value
		s.Jobs[index].Script = job.Script.Value.Commands
	}
}
