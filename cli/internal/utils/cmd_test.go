package utils

import (
	"cicd/cli/internal/model"
	"testing"
)

func TestFailedStdOutput(t *testing.T) {
	FailedStdOutput("error")
}
func TestSuccessStdOutput(t *testing.T) {
	SuccessStdOutput("ok")
}

func TestFormatYamlLocation(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		loc      *model.YAMLFileLocation
		want     string
	}{
		{"nil location", "file.yaml", nil, ""},
		{"valid location", "config.yaml", &model.YAMLFileLocation{Line: 10, Column: 5}, "config.yaml:10:5"},
		{"zero values", "test.yml", &model.YAMLFileLocation{Line: 0, Column: 0}, "test.yml:0:0"},
		{"empty filename", "", &model.YAMLFileLocation{Line: 1, Column: 1}, ":1:1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatYamlLocation(tt.filename, tt.loc); got != tt.want {
				t.Errorf("FormatYamlLocation() = %q, want %q", got, tt.want)
			}
		})
	}
}
