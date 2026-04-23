package api

import (
	"bytes"
	"cicd/control-plane/internal/infra/runner_pool"
	"cicd/control-plane/internal/models"
	"cicd/control-plane/internal/service/dryrun"
	"cicd/control-plane/internal/service/run"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	server := Server{}
	server.GetHealth(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	// Check status code
	if res.StatusCode != http.StatusOK {
		t.Errorf("status code = %d, want %d", res.StatusCode, http.StatusOK)
	}

	// Check content type
	contentType := res.Header.Get("Content-Type")
	if contentType != "text/plain" {
		t.Errorf("Content-Type = %q, want %q", contentType, "text/plain")
	}

	// Check body
	body := rec.Body.String()
	if body != "OK" {
		t.Errorf("body = %q, want %q", body, "OK")
	}
}

func TestGetV0Dryrun(t *testing.T) {
	tests := []struct {
		name             string
		body             any
		mockErr          error
		wantStatus       int
		wantBodyContains string
	}{
		{
			name:             "success",
			body:             models.RunConfiguration{},
			mockErr:          nil,
			wantStatus:       http.StatusOK,
			wantBodyContains: `null`,
		},
		{
			name:             "dryrun error",
			body:             models.RunConfiguration{},
			mockErr:          errors.New("something went wrong"),
			wantStatus:       http.StatusInternalServerError,
			wantBodyContains: "dryrun error",
		},
		{
			name:             "invalid request body",
			body:             "invalid json",
			mockErr:          nil,
			wantStatus:       http.StatusBadRequest,
			wantBodyContains: "Invalid request body",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reqBody []byte
			if s, ok := tt.body.(string); ok {
				reqBody = []byte(s)
			} else {
				reqBody, _ = json.Marshal(tt.body)
			}

			req := httptest.NewRequest(http.MethodGet, "/v0/dryrun", bytes.NewReader(reqBody))
			rec := httptest.NewRecorder()

			server := Server{
				DryrunV0: &dryrun.MockDryrunV0{Err: tt.mockErr},
			}
			server.GetV0Dryrun(rec, req)

			res := rec.Result()
			defer res.Body.Close()

			if res.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}

			body := rec.Body.String()
			if !bytes.Contains([]byte(body), []byte(tt.wantBodyContains)) {
				t.Errorf("body = %q, want to contain %q", body, tt.wantBodyContains)
			}
		})
	}
}

var tests = []struct {
	name             string
	body             any
	mockDryrunErr    error
	mockRunErr       error
	wantStatus       int
	wantBodyContains string
}{
	{
		name: "success",
		body: models.PostV0RunJSONRequestBody{
			Configuration: models.RunConfiguration{
				ApiVersion: "v0",
				Pipeline:   models.Pipeline{Name: "pipeline", Description: "description"},
				Stages: []models.Stage{
					{
						Name: "stage",
						Jobs: []models.Job{
							{Name: "job", Image: "image", Script: []string{"echo 1"}},
						},
					},
				},
			},
			Repository: "my-repo",
			Branch:     "main",
			Commit:     "abc123",
		},
		mockDryrunErr:    nil,
		mockRunErr:       nil,
		wantStatus:       http.StatusOK,
		wantBodyContains: "Pipeline run successfully",
	},
	{
		name:             "invalid request body",
		body:             "invalid json",
		mockDryrunErr:    nil,
		mockRunErr:       nil,
		wantStatus:       http.StatusBadRequest,
		wantBodyContains: "Invalid request body",
	},
	{
		name: "get execution order error",
		body: models.PostV0RunJSONRequestBody{
			Configuration: models.RunConfiguration{},
		},
		mockDryrunErr:    errors.New("dryrun failed"),
		mockRunErr:       nil,
		wantStatus:       http.StatusInternalServerError,
		wantBodyContains: "get execution order error",
	},
	{
		name: "run error",
		body: models.PostV0RunJSONRequestBody{
			Configuration: models.RunConfiguration{},
		},
		mockDryrunErr:    nil,
		mockRunErr:       errors.New("run failed"),
		wantStatus:       http.StatusInternalServerError,
		wantBodyContains: "run error",
	},
}

func TestPostV0Run(t *testing.T) {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reqBody []byte
			if s, ok := tt.body.(string); ok {
				reqBody = []byte(s)
			} else {
				reqBody, _ = json.Marshal(tt.body)
			}

			req := httptest.NewRequest(http.MethodPost, "/v0/run", bytes.NewReader(reqBody))
			rec := httptest.NewRecorder()

			server := Server{
				DryrunV0: &dryrun.MockDryrunV0{Err: tt.mockDryrunErr},
				RunV0:    &run.MockRunV0{Err: tt.mockRunErr},
			}
			server.PostV0Run(rec, req)

			res := rec.Result()
			defer res.Body.Close()

			if res.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}

			body := rec.Body.String()
			if !bytes.Contains([]byte(body), []byte(tt.wantBodyContains)) {
				t.Errorf("body = %q, want to contain %q", body, tt.wantBodyContains)
			}
		})
	}
}

func TestPostV1Run(t *testing.T) {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reqBody []byte
			if s, ok := tt.body.(string); ok {
				reqBody = []byte(s)
			} else {
				reqBody, _ = json.Marshal(tt.body)
			}

			req := httptest.NewRequest(http.MethodPost, "/v1/run", bytes.NewReader(reqBody))
			rec := httptest.NewRecorder()

			server := Server{
				DryrunV0: &dryrun.MockDryrunV0{Err: tt.mockDryrunErr},
				RunV1: &run.MockRunV1{
					RunnerPool: *runner_pool.NewMockRunnerPool(),
					Err:        tt.mockRunErr,
				},
			}
			server.PostV1Run(rec, req)

			res := rec.Result()
			defer res.Body.Close()

			if res.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}

			body := rec.Body.String()
			if !bytes.Contains([]byte(body), []byte(tt.wantBodyContains)) {
				t.Errorf("body = %q, want to contain %q", body, tt.wantBodyContains)
			}
		})
	}
}

func TestPostV2Run(t *testing.T) {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reqBody []byte
			if s, ok := tt.body.(string); ok {
				reqBody = []byte(s)
			} else {
				reqBody, _ = json.Marshal(tt.body)
			}

			req := httptest.NewRequest(http.MethodPost, "/v2/run", bytes.NewReader(reqBody))
			rec := httptest.NewRecorder()

			server := Server{
				DryrunV0: &dryrun.MockDryrunV0{Err: tt.mockDryrunErr},
				RunV2:    &run.MockRunV2{Err: tt.mockRunErr},
			}
			server.PostV2Run(rec, req, models.PostV2RunParams{})

			res := rec.Result()
			defer res.Body.Close()

			if res.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}

			body := rec.Body.String()
			if !bytes.Contains([]byte(body), []byte(tt.wantBodyContains)) {
				t.Errorf("body = %q, want to contain %q", body, tt.wantBodyContains)
			}
		})
	}
}
