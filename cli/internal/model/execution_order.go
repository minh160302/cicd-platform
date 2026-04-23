package model

type ExecutionOrder struct {
	Pipeline PipelineExecutionOrder `json:"pipeline"`
	Stages   []StageExecutionOrder  `json:"stages"`
}

type PipelineExecutionOrder struct {
	Description string `json:"description"`
	Name        string `json:"name"`
}

type StageExecutionOrder struct {
	Name     string                `json:"name"`
	Clusters [][][]JobExecutionOrder `json:"clusters"`
}

type JobExecutionOrder struct {
	Image  string   `json:"image"`
	Name   string   `json:"name"`
	Needs  []string `json:"needs,omitempty"`
	Script []string `json:"script"`
}
