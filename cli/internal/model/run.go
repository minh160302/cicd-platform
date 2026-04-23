package model

type RunRequestBody = GetV0DryrunRequestBody

type PostV0RunRequestBody struct {
	Configuration RunRequestBody `json:"configuration"`
	Repository    string         `json:"repository"`
	Branch        string         `json:"branch"`
	Commit        string         `json:"commit"`
}

type PostV0RunResponse struct {
	Message string `json:"message"`
}
