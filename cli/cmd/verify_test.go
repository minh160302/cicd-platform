package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyCmd(t *testing.T) {
	validConfig := func(name string) string {
		return `apiVersion: v1
pipeline:
  name: ` + name + `
stages: [build]
job1:
  stage: build
  image: golang
  script: go build
`
	}

	tests := []struct {
		name    string
		args    []string
		setup   func(t *testing.T) string
		wantErr bool
	}{
		{
			name: "single file valid",
			setup: func(t *testing.T) string {
				f := filepath.Join(t.TempDir(), "pipeline.yaml")
				os.WriteFile(f, []byte(validConfig("mypipeline")), 0644)

				return f
			},
		},
		{
			name: "directory with valid files",
			setup: func(t *testing.T) string {
				dir := t.TempDir()
				os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(validConfig("pipeline-a")), 0644)
				os.WriteFile(filepath.Join(dir, "b.yaml"), []byte(validConfig("pipeline-b")), 0644)

				return dir
			},
		},
		{
			name: "single file skips uniqueness check",
			setup: func(t *testing.T) string {
				f := filepath.Join(t.TempDir(), "pipeline.yaml")
				os.WriteFile(f, []byte(validConfig("any-name")), 0644)

				return f
			},
		},
		{
			name:    "no arguments",
			args:    []string{},
			wantErr: true,
		},
		{
			name: "directory ignores non-yaml files",
			setup: func(t *testing.T) string {
				dir := t.TempDir()
				os.WriteFile(filepath.Join(dir, "valid.yaml"), []byte(validConfig("p1")), 0644)
				os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("not yaml"), 0644)

				return dir
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := tt.args
			if tt.setup != nil {
				args = []string{tt.setup(t)}
			}

			cmd := rootCmd
			cmd.SetArgs(append([]string{"verify"}, args...))

			outBuf := new(bytes.Buffer)
			errBuf := new(bytes.Buffer)

			cmd.SetOut(outBuf)
			cmd.SetErr(errBuf)

			err := cmd.Execute()
			output := outBuf.String() + errBuf.String()
			hasError := err != nil || strings.Contains(output, "error") || strings.Contains(output, "FAIL")

			if tt.wantErr && !hasError {
				t.Error("expected error, got none")
			}

			if !tt.wantErr && hasError {
				t.Errorf("unexpected error: %v, output: %s", err, output)
			}
		})
	}
}

func TestVerifyConfigScenarios(t *testing.T) {
	tests := []struct {
		name    string
		config  string
		wantErr bool
	}{
		{
			name: "valid minimal config",
			config: `
apiVersion: v1
pipeline:
  name: test
stages:
  - build
job1:
  stage: build
  image: golang
  script: go build
`,
		},
		{
			name: "missing apiVersion",
			config: `
pipeline:
  name: test
stages:
  - build
job1:
  stage: build
  image: golang
  script: go build
`,
			wantErr: true,
		},
		{
			name: "invalid apiVersion",
			config: `
apiVersion: v120
pipeline:
  name: test
stages:
  - build
job1:
  stage: build
  image: golang
  script: go build
`,
			wantErr: true,
		},
		{
			name: "missing pipeline name",
			config: `
apiVersion: v1
pipeline:
  description: no name
job1:
  stage: build
  image: golang
  script: go build
`,
			wantErr: true,
		},
		{
			name: "job missing stage",
			config: `
apiVersion: v1
pipeline:
  name: test
job1:
  image: golang
  script: go build
`,
			wantErr: true,
		},
		{
			name: "job missing image",
			config: `
apiVersion: v1
pipeline:
  name: test
job1:
  stage: build
  script: go build
`,
			wantErr: true,
		},
		{
			name: "job missing script",
			config: `
apiVersion: v1
pipeline:
  name: test
job1:
  stage: build
  image: golang
`,
			wantErr: true,
		},
		{
			name: "empty stages",
			config: `
apiVersion: v1
pipeline:
  name: test
stages: []
`,
			wantErr: true,
		},
		{
			name: "empty stage name",
			config: `
apiVersion: v1
pipeline:
  name: test
stages:
  - build 
  - test
  - 
`,
			wantErr: true,
		},
		{
			name: "invalid stage reference",
			config: `
apiVersion: v1
pipeline:
  name: test
stages: [build, test]
job1:
  stage: deploy
  image: golang
  script: go build
`,
			wantErr: true,
		},
		{
			name: "script as list",
			config: `
apiVersion: v1
pipeline:
  name: test
stages: [build]
job1:
  stage: build
  image: golang
  script:
    - go build
    - go test
`,
		},
		{
			name: "job depends on itself",
			config: `
apiVersion: v0
pipeline:
  name: example1
  description: Complicated scenario 1
stages: [s1]

j2: {stage: s1, image: golang:1.25.6-alpine, needs: [j2], script: echo j2}
`,
			wantErr: true,
		},
		{
			name: "complex valid",
			config: `
apiVersion: v0
pipeline:
  name: example1
  description: Complicated scenario 1
stages: [s1, s2, s3]

j1: {stage: s1, image: golang:1.25.6-alpine, script: echo j1}
j2: {stage: s1, image: golang:1.25.6-alpine, needs: [j1], script: echo j2}
j3: {stage: s1, image: golang:1.25.6-alpine, needs: [j2,j4], script: echo j3}
j4: {stage: s1, image: golang:1.25.6-alpine, needs: [j1], script: echo j4}
j5: {stage: s2, image: golang:1.25.6-alpine, script: echo j5}
j6: {stage: s2, image: golang:1.25.6-alpine, needs: [j5], script: echo j6}
j7: {stage: s3, image: golang:1.25.6-alpine, script: echo j7}
j8: {stage: s1, image: golang:1.25.6-alpine, needs: [j1], script: echo j8}
`,
		},
		{
			name: "complex valid with cyclic dependency",
			config: `
apiVersion: v0
pipeline:
  name: example1
  description: Complicated scenario 1
stages: [s1, s2, s3]

j1: {stage: s1, image: golang:1.25.6-alpine, script: echo j1}
j2: {stage: s1, image: golang:1.25.6-alpine, needs: [j1], script: echo j2}
j3: {stage: s1, image: golang:1.25.6-alpine, needs: [j2,j4], script: echo j3}
j4: {stage: s1, image: golang:1.25.6-alpine, needs: [j1.j3], script: echo j4}
j5: {stage: s2, image: golang:1.25.6-alpine, script: echo j5}
j6: {stage: s2, image: golang:1.25.6-alpine, needs: [j5], script: echo j6}
j7: {stage: s3, image: golang:1.25.6-alpine, script: echo j7}
j8: {stage: s1, image: golang:1.25.6-alpine, needs: [j1], script: echo j8}
`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()

			f := filepath.Join(dir, "cicd.yaml")
			if err := os.WriteFile(f, []byte(tt.config), 0644); err != nil {
				t.Fatal(err)
			}

			// Capture both stdout and stderr
			oldStdout := os.Stdout
			oldStderr := os.Stderr
			rOut, wOut, _ := os.Pipe()
			rErr, wErr, _ := os.Pipe()
			os.Stdout = wOut
			os.Stderr = wErr

			rootCmd.SetArgs([]string{"verify", f})
			err := rootCmd.Execute()

			wOut.Close()
			wErr.Close()

			var bufOut, bufErr bytes.Buffer
			bufOut.ReadFrom(rOut)
			bufErr.ReadFrom(rErr)

			os.Stdout = oldStdout
			os.Stderr = oldStderr

			output := bufOut.String() + bufErr.String()

			hasErr := err != nil || strings.Contains(output, "verify configuration error")

			if tt.wantErr && !hasErr {
				t.Errorf("expected error, got success. output: %s", output)
			}

			if !tt.wantErr && hasErr {
				t.Errorf("expected success, got error: %v, output: %s", err, output)
			}
		})
	}
}
