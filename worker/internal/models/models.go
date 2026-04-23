package models

type WorkerPayload struct {
	Repository    string                 `json:"repository"`
	Branch        string                 `json:"branch"`
	Commit        string                 `json:"commit"`
	Configuration WorkerJobConfiguration `json:"configuration"`
}

type WorkerJobConfiguration struct {
	Pipeline string `json:"pipeline"`
	Stage    string `json:"stage"`
	Job      struct {
		Name   string   `json:"name"`
		Image  string   `json:"image"`
		Script []string `json:"script"`
	} `json:"job"`
}
