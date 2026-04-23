package model

// CacheVerifyRequestBody defines model for CacheVerifyRequestBody.
type CacheVerifyRequestBody struct {
	Branch     string `json:"branch"`
	Commit     string `json:"commit"`
	Pipeline   string `json:"pipeline"`
	Repository string `json:"repository"`
}

// CacheVerifyResponse defines model for CacheVerifyResponse.
type CacheVerifyResponse struct {
	IsLatest bool `json:"isLatest"`
}
