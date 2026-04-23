package runner

import (
	"cicd/control-plane/internal/models"
	"encoding/json"
	"testing"
)

func TestConstructWorkerPayload(t *testing.T) {
	tests := []struct {
		name         string
		job          models.Job
		repository   string
		branch       string
		commit       string
		pipelineName string
		stageName    string
		want         WorkerPayload
	}{
		{
			name: "basic job",
			job: models.Job{
				Name:   "test-job",
				Image:  "golang:1.21",
				Script: []string{"go test ./..."},
			},
			repository:   "org/repo",
			branch:       "main",
			commit:       "abc123",
			pipelineName: "ci",
			stageName:    "test",
			want: WorkerPayload{
				Repository: "org/repo",
				Branch:     "main",
				Commit:     "abc123",
				Configuration: WorkerJobPayload{
					Pipeline: "ci",
					Stage:    "test",
					Job: WorkerJobConfiguration{
						Name:   "test-job",
						Image:  "golang:1.21",
						Script: []string{"go test ./..."},
					},
				},
			},
		},
		{
			name: "multiple scripts",
			job: models.Job{
				Name:   "build",
				Image:  "node:18",
				Script: []string{"npm install", "npm run build", "npm test"},
			},
			repository:   "company/app",
			branch:       "feature/x",
			commit:       "def456",
			pipelineName: "deploy",
			stageName:    "build",
			want: WorkerPayload{
				Repository: "company/app",
				Branch:     "feature/x",
				Commit:     "def456",
				Configuration: WorkerJobPayload{
					Pipeline: "deploy",
					Stage:    "build",
					Job: WorkerJobConfiguration{
						Name:   "build",
						Image:  "node:18",
						Script: []string{"npm install", "npm run build", "npm test"},
					},
				},
			},
		},
		{
			name: "empty script",
			job: models.Job{
				Name:   "noop",
				Image:  "alpine",
				Script: []string{},
			},
			repository:   "test/empty",
			branch:       "dev",
			commit:       "000000",
			pipelineName: "empty",
			stageName:    "empty",
			want: WorkerPayload{
				Repository: "test/empty",
				Branch:     "dev",
				Commit:     "000000",
				Configuration: WorkerJobPayload{
					Pipeline: "empty",
					Stage:    "empty",
					Job: WorkerJobConfiguration{
						Name:   "noop",
						Image:  "alpine",
						Script: []string{},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := constructWorkerPayload(tt.job, tt.repository, tt.branch, tt.commit, tt.pipelineName, tt.stageName)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			var gotPayload WorkerPayload
			if err := json.Unmarshal([]byte(got), &gotPayload); err != nil {
				t.Fatalf("failed to unmarshal result: %v", err)
			}

			if gotPayload.Repository != tt.want.Repository {
				t.Errorf("Repository = %q, want %q", gotPayload.Repository, tt.want.Repository)
			}

			if gotPayload.Branch != tt.want.Branch {
				t.Errorf("Branch = %q, want %q", gotPayload.Branch, tt.want.Branch)
			}

			if gotPayload.Commit != tt.want.Commit {
				t.Errorf("Commit = %q, want %q", gotPayload.Commit, tt.want.Commit)
			}

			if gotPayload.Configuration.Pipeline != tt.want.Configuration.Pipeline {
				t.Errorf("Pipeline = %q, want %q", gotPayload.Configuration.Pipeline, tt.want.Configuration.Pipeline)
			}

			if gotPayload.Configuration.Stage != tt.want.Configuration.Stage {
				t.Errorf("Stage = %q, want %q", gotPayload.Configuration.Stage, tt.want.Configuration.Stage)
			}

			if gotPayload.Configuration.Job.Name != tt.want.Configuration.Job.Name {
				t.Errorf("Job.Name = %q, want %q", gotPayload.Configuration.Job.Name, tt.want.Configuration.Job.Name)
			}

			if gotPayload.Configuration.Job.Image != tt.want.Configuration.Job.Image {
				t.Errorf("Job.Image = %q, want %q", gotPayload.Configuration.Job.Image, tt.want.Configuration.Job.Image)
			}

			if len(gotPayload.Configuration.Job.Script) != len(tt.want.Configuration.Job.Script) {
				t.Errorf("Job.Script length = %d, want %d", len(gotPayload.Configuration.Job.Script), len(tt.want.Configuration.Job.Script))
			}

			for i := range tt.want.Configuration.Job.Script {
				if gotPayload.Configuration.Job.Script[i] != tt.want.Configuration.Job.Script[i] {
					t.Errorf("Job.Script[%d] = %q, want %q", i, gotPayload.Configuration.Job.Script[i], tt.want.Configuration.Job.Script[i])
				}
			}
		})
	}
}

func TestParseWorkerEnvVars(t *testing.T) {
	tests := []struct {
		name    string
		env     WorkerEnv
		want    []string
		wantErr bool
	}{
		{
			name:    "valid token",
			env:     WorkerEnv{GithubToken: "ghp_abc123"},
			want:    []string{"GITHUB_TOKEN=ghp_abc123"},
			wantErr: false,
		},
		{
			name:    "empty token",
			env:     WorkerEnv{GithubToken: ""},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseWorkerEnvVars(tt.env)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(got) != len(tt.want) {
				t.Fatalf("got %d env vars, want %d", len(got), len(tt.want))
			}

			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Errorf("env[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}
