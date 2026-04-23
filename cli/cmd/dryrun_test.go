package cmd

import (
	"bytes"
	"cicd/cli/internal/config"
	"cicd/cli/internal/model"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDryrunCmd(t *testing.T) {
	validConfig := `apiVersion: v1
pipeline:
  name: test-pipeline
stages: [build]
job1:
  stage: build
  image: golang
  script: go build
`
	// [[[ {name: job1} ]]] = 1 cluster with 1 level with 1 job
	mockResponse := `{"pipeline":{"name":"test-pipeline"},"stages":[{"name":"build","clusters":[[[{"name":"job1"}]]]}]}`

	tests := []struct {
		name    string
		args    []string
		setup   func(t *testing.T) string
		handler http.HandlerFunc
		wantErr bool
	}{
		{
			name: "valid file succeeds",
			setup: func(t *testing.T) string {
				f := filepath.Join(t.TempDir(), "pipeline.yaml")
				os.WriteFile(f, []byte(validConfig), 0644)

				return f
			},
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(mockResponse))
			},
		},
		{
			name: "valid yml extension",
			setup: func(t *testing.T) string {
				f := filepath.Join(t.TempDir(), "pipeline.yml")
				os.WriteFile(f, []byte(validConfig), 0644)

				return f
			},
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(mockResponse))
			},
		},
		{
			name:    "no arguments",
			args:    []string{},
			wantErr: true,
		},
		{
			name: "input is a directory",
			setup: func(t *testing.T) string {
				return t.TempDir()
			},
			wantErr: true,
		},
		{
			name: "non-yaml file",
			setup: func(t *testing.T) string {
				f := filepath.Join(t.TempDir(), "config.txt")
				os.WriteFile(f, []byte("not yaml"), 0644)

				return f
			},
			wantErr: true,
		},
		{
			name: "file does not exist",
			setup: func(t *testing.T) string {
				return filepath.Join(t.TempDir(), "nonexistent.yaml")
			},
			wantErr: true,
		},
		{
			name: "invalid yaml content",
			setup: func(t *testing.T) string {
				f := filepath.Join(t.TempDir(), "bad.yaml")
				os.WriteFile(f, []byte(":::invalid:::"), 0644)

				return f
			},
			wantErr: true,
		},
		{
			name: "config validation fails",
			setup: func(t *testing.T) string {
				f := filepath.Join(t.TempDir(), "invalid.yaml")
				os.WriteFile(f, []byte(`apiVersion: v1
pipeline:
  name: test
job1:
  stage: build
  script: echo hi
`), 0644)

				return f
			},
			wantErr: true,
		},
		{
			name: "API call fails",
			setup: func(t *testing.T) string {
				f := filepath.Join(t.TempDir(), "pipeline.yaml")
				os.WriteFile(f, []byte(validConfig), 0644)

				return f
			},
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{"error":"server error"}`))
			},
			wantErr: true,
		},
		{
			name: "API returns invalid JSON",
			setup: func(t *testing.T) string {
				f := filepath.Join(t.TempDir(), "pipeline.yaml")
				os.WriteFile(f, []byte(validConfig), 0644)

				return f
			},
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{invalid json}`))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var server *httptest.Server
			if tt.handler != nil {
				server = httptest.NewServer(tt.handler)
				defer server.Close()

				origURL := config.CONTROL_PLANE_URL
				config.CONTROL_PLANE_URL = server.URL

				defer func() { config.CONTROL_PLANE_URL = origURL }()
			}

			args := tt.args
			if tt.setup != nil {
				args = []string{tt.setup(t)}
			}

			oldStdout := os.Stdout
			oldStderr := os.Stderr
			rOut, wOut, _ := os.Pipe()
			rErr, wErr, _ := os.Pipe()
			os.Stdout = wOut
			os.Stderr = wErr

			rootCmd.SetArgs(append([]string{"dryrun"}, args...))
			err := rootCmd.Execute()

			wOut.Close()
			wErr.Close()

			var bufOut, bufErr bytes.Buffer
			bufOut.ReadFrom(rOut)
			bufErr.ReadFrom(rErr)

			os.Stdout = oldStdout
			os.Stderr = oldStderr

			output := bufOut.String() + bufErr.String()
			hasError := err != nil || strings.Contains(output, "dryrun command failed")

			if tt.wantErr && !hasError {
				t.Error("expected error, got none")
			}

			if !tt.wantErr && hasError {
				t.Errorf("unexpected error: %v, output: %s", err, output)
			}
		})
	}
}

func TestParseDryrunArguments(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) string
		wantErr string
	}{
		{
			name: "valid yaml file",
			setup: func(t *testing.T) string {
				f := filepath.Join(t.TempDir(), "config.yaml")
				os.WriteFile(f, []byte("test"), 0644)

				return f
			},
		},
		{
			name: "valid yml file",
			setup: func(t *testing.T) string {
				f := filepath.Join(t.TempDir(), "config.yml")
				os.WriteFile(f, []byte("test"), 0644)

				return f
			},
		},
		{
			name: "input is directory",
			setup: func(t *testing.T) string {
				return t.TempDir()
			},
			wantErr: "is not a file",
		},
		{
			name: "non-yaml extension",
			setup: func(t *testing.T) string {
				f := filepath.Join(t.TempDir(), "config.json")
				os.WriteFile(f, []byte("{}"), 0644)

				return f
			},
			wantErr: "is not a YAML file",
		},
		{
			name: "file does not exist",
			setup: func(t *testing.T) string {
				return filepath.Join(t.TempDir(), "missing.yaml")
			},
			wantErr: "does not exist",
		},
		{
			name: "path with whitespace trimmed",
			setup: func(t *testing.T) string {
				f := filepath.Join(t.TempDir(), "config.yaml")
				os.WriteFile(f, []byte("test"), 0644)

				return "  " + f + "  "
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arg := tt.setup(t)
			err := parseDryrunArguments([]string{arg})

			if tt.wantErr != "" {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("error %q should contain %q", err.Error(), tt.wantErr)
				}

				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestPrintOrder(t *testing.T) {
	tests := []struct {
		name     string
		order    string
		contains []string
	}{
		{
			name: "single stage single job",
			// [[[job1]]] = 1 cluster, 1 level, 1 job
			order: `{
				"pipeline": {"name": "my-pipeline"},
				"stages": [{"name": "build", "clusters": [[[{"name": "job1"}]]]}]
			}`,
			contains: []string{"my-pipeline", "build", "job1"},
		},
		{
			name: "multiple levels in cluster with arrow",
			// [[[a], [b], [c]]] = 1 cluster with 3 levels (sequential)
			order: `{
				"pipeline": {"name": "test"},
				"stages": [{"name": "build", "clusters": [[[{"name": "a"}], [{"name": "b"}], [{"name": "c"}]]]}]
			}`,
			contains: []string{"a", "→", "b", "→", "c"},
		},
		{
			name: "parallel jobs in same level",
			// [[[a, b, c]]] = 1 cluster, 1 level, 3 parallel jobs
			order: `{
				"pipeline": {"name": "test"},
				"stages": [{"name": "build", "clusters": [[[{"name": "a"}, {"name": "b"}, {"name": "c"}]]]}]
			}`,
			contains: []string{"[", "a", "b", "c", "]"},
		},
		{
			name: "multiple clusters with separator",
			// [[[job1]], [[job2]]] = 2 clusters
			order: `{
				"pipeline": {"name": "test"},
				"stages": [{"name": "build", "clusters": [[[{"name": "job1"}]], [[{"name": "job2"}]]]}]
			}`,
			contains: []string{"job1", "│", "job2"},
		},
		{
			name: "multiple stages",
			order: `{
				"pipeline": {"name": "test"},
				"stages": [
					{"name": "build", "clusters": [[[{"name": "compile"}]]]},
					{"name": "test", "clusters": [[[{"name": "unit"}]]]},
					{"name": "deploy", "clusters": [[[{"name": "prod"}]]]}
				]
			}`,
			contains: []string{"build", "compile", "test", "unit", "deploy", "prod"},
		},
		{
			name: "empty cluster skipped",
			order: `{
				"pipeline": {"name": "test"},
				"stages": [{"name": "build", "clusters": [[], [[{"name": "job1"}]]]}]
			}`,
			contains: []string{"job1"},
		},
		{
			name: "diamond pattern",
			// [[[j1], [j2, j4], [j3]]] = 1 cluster: level0=[j1], level1=[j2,j4], level2=[j3]
			order: `{
				"pipeline": {"name": "test"},
				"stages": [{"name": "build", "clusters": [[[{"name": "j1"}], [{"name": "j2"}, {"name": "j4"}], [{"name": "j3"}]]]}]
			}`,
			contains: []string{"j1", "→", "[", "j2", "j4", "]", "→", "j3"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var order model.ExecutionOrder
			if err := json.Unmarshal([]byte(tt.order), &order); err != nil {
				t.Fatalf("invalid test data: %v", err)
			}

			output := printOrder("", "", order, true)

			for _, s := range tt.contains {
				if !strings.Contains(output, s) {
					t.Errorf("output should contain %q, got: %s", s, output)
				}
			}
		})
	}
}

func TestPrintOrderLastLevelNoArrow(t *testing.T) {
	// [[[first], [last]]] = 2 levels, last level should not have arrow after it
	orderJSON := `{
		"pipeline": {"name": "test"},
		"stages": [{"name": "build", "clusters": [[[{"name": "first"}], [{"name": "last"}]]]}]
	}`

	var order model.ExecutionOrder
	json.Unmarshal([]byte(orderJSON), &order)

	output := printOrder("", "", order, true)

	idx := strings.LastIndex(output, "last")
	if idx == -1 {
		t.Fatal("output should contain 'last'")
	}

	afterLast := output[idx+4:]
	if strings.HasPrefix(strings.TrimSpace(afterLast), "→") {
		t.Error("last level should not be followed by arrow")
	}
}
