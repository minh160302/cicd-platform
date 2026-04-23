package model

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestConfigurationNode_UnmarshalYAML(t *testing.T) {
	var node ConfigurationNode[string]

	err := yaml.Unmarshal([]byte("test value"), &node)
	if err != nil {
		t.Fatal(err)
	}

	if node.Value != "test value" {
		t.Errorf("Value = %q, want %q", node.Value, "test value")
	}

	if node.Location == nil || node.Location.Line != 1 {
		t.Errorf("Location = %+v, want Line 1", node.Location)
	}
}

func TestScript_UnmarshalYAML(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want []string
	}{
		{"scalar", "echo hello", []string{"echo hello"}},
		{"sequence", "- cmd1\n- cmd2", []string{"cmd1", "cmd2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s Script
			if err := yaml.Unmarshal([]byte(tt.yaml), &s); err != nil {
				t.Fatal(err)
			}

			if len(s.Commands) != len(tt.want) {
				t.Fatalf("got %v, want %v", s.Commands, tt.want)
			}

			for i, cmd := range tt.want {
				if s.Commands[i] != cmd {
					t.Errorf("Commands[%d] = %q, want %q", i, s.Commands[i], cmd)
				}
			}
		})
	}
}

func TestCICDConfig_UnmarshalYAML(t *testing.T) {
	input := `
apiVersion: v1
pipeline:
  name: test
stages:
  - build
myjob:
  stage: build
  image: golang
  script: go build
`

	var cfg CICDConfig
	if err := yaml.Unmarshal([]byte(input), &cfg); err != nil {
		t.Fatal(err)
	}

	// Reserved fields parsed
	if cfg.APIVersion.Value != "v1" {
		t.Errorf("APIVersion = %q, want %q", cfg.APIVersion.Value, "v1")
	}

	if cfg.Pipeline.Value.Name.Value != "test" {
		t.Errorf("Pipeline.Name = %q, want %q", cfg.Pipeline.Value.Name.Value, "test")
	}

	if len(cfg.Stages.Value) != 1 || cfg.Stages.Value[0] != "build" {
		t.Errorf("Stages = %v, want [build]", cfg.Stages.Value)
	}

	// Job parsed with name and location
	job, ok := cfg.Jobs["myjob"]
	if !ok {
		t.Fatal("myjob not found")
	}

	if job.Value.Name != "myjob" {
		t.Errorf("Job.Name = %q, want %q", job.Value.Name, "myjob")
	}

	if job.Value.Stage.Value != "build" {
		t.Errorf("Job.Stage = %q, want %q", job.Value.Stage.Value, "build")
	}

	if job.Location == nil {
		t.Error("Job.Location is nil")
	}
}

func TestCICDConfig_ReservedKeysNotInJobs(t *testing.T) {
	input := `
apiVersion: v1
pipeline:
  name: p
stages:
  - test
`

	var cfg CICDConfig
	if err := yaml.Unmarshal([]byte(input), &cfg); err != nil {
		t.Fatal(err)
	}

	for key := range reservedKeys {
		if _, ok := cfg.Jobs[key]; ok {
			t.Errorf("reserved key %q should not be in Jobs", key)
		}
	}
}

func TestCICDConfig_UnmarshalYAML_Errors(t *testing.T) {
	tests := []struct {
		name string
		yaml string
	}{
		{"invalid reserved field", "stages:\n  nested:\n    invalid: true"},
		{"invalid job structure", "apiVersion: v1\nmyjob:\n  stage:\n    nested: invalid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cfg CICDConfig
			if err := yaml.Unmarshal([]byte(tt.yaml), &cfg); err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}
