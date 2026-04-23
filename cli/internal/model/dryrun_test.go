package model

import "testing"

func TestGetV0DryrunRequestBody_Transform(t *testing.T) {
	t.Run("nil config", func(t *testing.T) {
		var body GetV0DryrunRequestBody
		body.Transform(nil, "repo", "main", "latest")

		if body.APIVersion != "" || body.Pipeline.Name != "" || len(body.Stages) != 0 {
			t.Error("expected empty body for nil config")
		}
	})

	t.Run("valid config", func(t *testing.T) {
		cfg := &CICDConfig{
			APIVersion: ConfigurationNode[string]{Value: "v1"},
			Pipeline: ConfigurationNode[Pipeline]{Value: Pipeline{
				Name:        ConfigurationNode[string]{Value: "my-pipeline"},
				Description: ConfigurationNode[string]{Value: "desc"},
			}},
			Stages: ConfigurationNode[[]string]{Value: []string{"build", "test"}},
			Jobs: map[string]ConfigurationNode[Job]{
				"job1": {Value: Job{
					Name:   "job1",
					Stage:  ConfigurationNode[string]{Value: "build"},
					Image:  ConfigurationNode[string]{Value: "golang:1.21"},
					Script: ConfigurationNode[Script]{Value: Script{Commands: []string{"go build"}}},
				}},
				"job2": {Value: Job{
					Name:   "job2",
					Stage:  ConfigurationNode[string]{Value: "test"},
					Image:  ConfigurationNode[string]{Value: "golang:1.21"},
					Script: ConfigurationNode[Script]{Value: Script{Commands: []string{"go test"}}},
					Needs:  ConfigurationNode[[]string]{Value: []string{"job1"}},
				}},
			},
		}

		var body GetV0DryrunRequestBody
		body.Transform(cfg, "repo", "main", "latest")

		if body.APIVersion != "v1" {
			t.Errorf("APIVersion = %q, want %q", body.APIVersion, "v1")
		}

		if body.Pipeline.Name != "my-pipeline" {
			t.Errorf("Pipeline.Name = %q, want %q", body.Pipeline.Name, "my-pipeline")
		}

		if len(body.Stages) != 2 {
			t.Fatalf("len(Stages) = %d, want 2", len(body.Stages))
		}

		stageMap := make(map[string]GetV0DryrunRequestBodyStage)
		for _, s := range body.Stages {
			stageMap[s.Name] = s
		}

		if build, ok := stageMap["build"]; !ok || len(build.Jobs) != 1 || build.Jobs[0].Name != "job1" {
			t.Error("build stage mismatch")
		}

		if test, ok := stageMap["test"]; !ok || len(test.Jobs) != 1 || test.Jobs[0].Needs[0] != "job1" {
			t.Error("test stage mismatch")
		}
	})
}

func TestGetV0DryrunRequestBodyStage_Transform(t *testing.T) {
	jobs := []Job{{
		Name:   "j1",
		Image:  ConfigurationNode[string]{Value: "img1"},
		Script: ConfigurationNode[Script]{Value: Script{Commands: []string{"cmd1", "cmd2"}}},
		Needs:  ConfigurationNode[[]string]{Value: []string{"dep1"}},
	}}

	var s GetV0DryrunRequestBodyStage
	s.Transform("repo", "pipeline", "stage1", jobs)

	if s.Name != "stage1" {
		t.Errorf("Name = %q, want %q", s.Name, "stage1")
	}

	if len(s.Jobs) != 1 || s.Jobs[0].Name != "j1" || s.Jobs[0].Image != "img1" {
		t.Error("job transform mismatch")
	}

	if len(s.Jobs[0].Script) != 2 || s.Jobs[0].Script[0] != "cmd1" {
		t.Error("script mismatch")
	}

	if s.Jobs[0].Needs[0] != "dep1" {
		t.Error("needs mismatch")
	}
}
