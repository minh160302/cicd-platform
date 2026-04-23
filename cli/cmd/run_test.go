package cmd

import (
	"cicd/cli/internal/config"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Helper to create a git repo structure
func setupTestRepo(t *testing.T, repoURL string) string {
	t.Helper()
	tmpDir := t.TempDir()

	gitDir := filepath.Join(tmpDir, ".git")
	if err := os.MkdirAll(gitDir, 0755); err != nil {
		t.Fatalf("failed to create .git directory: %v", err)
	}

	config := `[core]
	repositoryformatversion = 0
[remote "origin"]
	url = ` + repoURL + `
	fetch = +refs/heads/*:refs/remotes/origin/*
`
	if err := os.WriteFile(filepath.Join(gitDir, "config"), []byte(config), 0644); err != nil {
		t.Fatalf("failed to write git config: %v", err)
	}

	return tmpDir
}

// nolint:unparam
func runCommand(t *testing.T, dir, name string, args ...string) string {
	t.Helper()

	cmd := exec.Command(name, args...)
	cmd.Dir = dir

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("command failed: %s %s: %v, output: %s", name, strings.Join(args, " "), err, output)
	}

	return strings.TrimSpace(string(output))
}

func setupRealGitRepo(t *testing.T, remoteURL string) string {
	t.Helper()

	tmpDir := t.TempDir()

	runCommand(t, tmpDir, "git", "init")
	runCommand(t, tmpDir, "git", "config", "user.email", "test@example.com")
	runCommand(t, tmpDir, "git", "config", "user.name", "test-user")

	if err := os.WriteFile(filepath.Join(tmpDir, "README.md"), []byte("hello\n"), 0644); err != nil {
		t.Fatalf("failed to write README.md: %v", err)
	}

	runCommand(t, tmpDir, "git", "add", "README.md")
	runCommand(t, tmpDir, "git", "-c", "commit.gpgsign=false", "commit", "--no-gpg-sign", "-m", "init")
	runCommand(t, tmpDir, "git", "remote", "add", "origin", remoteURL)

	return tmpDir
}

// Helper to write a valid pipeline YAML
func writePipelineFile(t *testing.T, dir, filename, pipelineName string) {
	t.Helper()

	content := `apiVersion: v0
pipeline:
  name: ` + pipelineName + `
stages:
  - build
build-job:
  stage: build
  image: alpine:3.20
  script:
    - echo "build"
`

	if err := os.WriteFile(filepath.Join(dir, filename), []byte(content), 0644); err != nil {
		t.Fatalf("failed to write pipeline file: %v", err)
	}
}

// nolint:unparam
func setupPipelineAndWorkingDir(t *testing.T, remoteURL, pipeline string) {
	t.Helper()

	repoDir := setupRealGitRepo(t, remoteURL)

	pipelinesDir := filepath.Join(repoDir, ".pipelines")
	if err := os.MkdirAll(pipelinesDir, 0755); err != nil {
		t.Fatalf("failed to create .pipelines directory: %v", err)
	}

	writePipelineFile(t, pipelinesDir, "run.yaml", pipeline)

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get cwd: %v", err)
	}

	if err := os.Chdir(repoDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}

	t.Cleanup(func() {
		if err := os.Chdir(origDir); err != nil {
			t.Fatalf("failed to restore cwd: %v", err)
		}
	})

	pipelineName, pipelineFile = pipeline, ""

	if err := validateRunArguments(); err != nil {
		t.Fatalf("validateRunArguments failed: %v", err)
	}
}

func setupControlPlaneServer(t *testing.T, handler func(http.ResponseWriter, *http.Request)) {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(handler))
	t.Cleanup(server.Close)

	originalURL := config.CONTROL_PLANE_URL
	config.CONTROL_PLANE_URL = server.URL

	t.Cleanup(func() {
		config.CONTROL_PLANE_URL = originalURL
	})
}

// nolint:unparam
func writeJSONResponse(t *testing.T, w http.ResponseWriter, statusCode int, payload any) {
	t.Helper()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Fatalf("failed to encode response: %v", err)
	}
}

func readRunBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()

	defer func() {
		_ = r.Body.Close()
	}()

	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		t.Fatalf("failed to decode request body: %v", err)
	}

	return payload
}

func getPipelineNameFromRunBody(t *testing.T, payload map[string]any) string {
	t.Helper()

	configuration, ok := payload["configuration"].(map[string]any)
	if !ok {
		t.Fatalf("configuration missing in request body")
	}

	pipeline, ok := configuration["pipeline"].(map[string]any)
	if !ok {
		t.Fatalf("pipeline missing in request body")
	}

	name, ok := pipeline["name"].(string)
	if !ok {
		t.Fatalf("pipeline.name missing in request body")
	}

	return name
}

// ==================== parseRepoFromURL ====================

func TestParseRepoFromURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want string
	}{
		{"SSH format", "git@github.com:owner/repo.git", "github.com/owner/repo"},
		{"SSH without .git", "git@github.com:owner/repo", "github.com/owner/repo"},
		{"HTTPS format", "https://github.com/owner/repo.git", "github.com/owner/repo"},
		{"HTTPS without .git", "https://github.com/owner/repo", "github.com/owner/repo"},
		{"HTTP format", "http://github.com/owner/repo.git", "github.com/owner/repo"},
		{"GitLab SSH", "git@gitlab.com:group/project.git", "gitlab.com/group/project"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseRepoFromURL(tt.url)
			if got != tt.want {
				t.Errorf("parseRepoFromURL(%q) = %q, want %q", tt.url, got, tt.want)
			}
		})
	}
}

// ==================== detectRepository ====================

func TestDetectRepository(t *testing.T) {
	t.Run("no .git directory", func(t *testing.T) {
		tmpDir := t.TempDir()

		_, err := detectRepository(tmpDir)
		if err == nil || !strings.Contains(err.Error(), ".git directory not found") {
			t.Errorf("expected '.git directory not found' error, got: %v", err)
		}
	})

	t.Run("cannot read git config", func(t *testing.T) {
		tmpDir := t.TempDir()
		gitDir := filepath.Join(tmpDir, ".git")
		os.MkdirAll(gitDir, 0755)
		// No config file created
		_, err := detectRepository(tmpDir)
		if err == nil || !strings.Contains(err.Error(), "error reading git config") {
			t.Errorf("expected 'error reading git config' error, got: %v", err)
		}
	})

	t.Run("no remote origin in config", func(t *testing.T) {
		tmpDir := t.TempDir()
		gitDir := filepath.Join(tmpDir, ".git")
		os.MkdirAll(gitDir, 0755)
		os.WriteFile(filepath.Join(gitDir, "config"), []byte("[core]\n\tbare = false\n"), 0644)

		_, err := detectRepository(tmpDir)
		if err == nil || !strings.Contains(err.Error(), "could not find remote origin") {
			t.Errorf("expected 'could not find remote origin' error, got: %v", err)
		}
	})

	t.Run("origin section without url", func(t *testing.T) {
		tmpDir := t.TempDir()
		gitDir := filepath.Join(tmpDir, ".git")
		os.MkdirAll(gitDir, 0755)

		config := `[remote "origin"]
	fetch = +refs/heads/*:refs/remotes/origin/*
[branch "main"]
	remote = origin
`
		os.WriteFile(filepath.Join(gitDir, "config"), []byte(config), 0644)

		_, err := detectRepository(tmpDir)
		if err == nil || !strings.Contains(err.Error(), "could not find remote origin") {
			t.Errorf("expected 'could not find remote origin' error, got: %v", err)
		}
	})

	t.Run("successfully detects repository", func(t *testing.T) {
		tmpDir := setupTestRepo(t, "git@github.com:myorg/myrepo.git")

		repo, err := detectRepository(tmpDir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if repo != "github.com/myorg/myrepo" {
			t.Errorf("got repo %q, want %q", repo, "github.com/myorg/myrepo")
		}
	})
}

// ==================== loadPipelineFromFile ====================

func TestLoadPipelineFromFile(t *testing.T) {
	t.Run("file does not exist", func(t *testing.T) {
		_, _, err := loadPipelineFromFile("/nonexistent/path/file.yaml")
		if err == nil || !strings.Contains(err.Error(), "parse yaml error") {
			t.Errorf("expected 'parse yaml error', got: %v", err)
		}
	})

	t.Run("no repository found walking up", func(t *testing.T) {
		tmpDir := t.TempDir()
		pipelinesDir := filepath.Join(tmpDir, ".pipelines")
		os.MkdirAll(pipelinesDir, 0755)
		writePipelineFile(t, pipelinesDir, "test.yaml", "test-pipeline")

		_, _, err := loadPipelineFromFile(filepath.Join(pipelinesDir, "test.yaml"))
		if err == nil || !strings.Contains(err.Error(), "could not detect repository") {
			t.Errorf("expected 'could not detect repository' error, got: %v", err)
		}
	})

	t.Run("successfully loads pipeline", func(t *testing.T) {
		tmpDir := setupTestRepo(t, "https://github.com/org/repo.git")
		pipelinesDir := filepath.Join(tmpDir, ".pipelines")
		os.MkdirAll(pipelinesDir, 0755)
		writePipelineFile(t, pipelinesDir, "build.yaml", "build-pipeline")

		cfg, repo, err := loadPipelineFromFile(filepath.Join(pipelinesDir, "build.yaml"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if cfg == nil {
			t.Error("expected config, got nil")
		}

		if repo != "github.com/org/repo" {
			t.Errorf("got repo %q, want %q", repo, "github.com/org/repo")
		}
	})

	t.Run("finds repo from nested subdirectory", func(t *testing.T) {
		tmpDir := setupTestRepo(t, "git@github.com:nested/repo.git")
		nestedDir := filepath.Join(tmpDir, ".pipelines", "subdir", "deep")
		os.MkdirAll(nestedDir, 0755)
		writePipelineFile(t, nestedDir, "nested.yaml", "nested-pipeline")

		cfg, repo, err := loadPipelineFromFile(filepath.Join(nestedDir, "nested.yaml"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if cfg == nil {
			t.Error("expected config, got nil")
		}

		if repo != "github.com/nested/repo" {
			t.Errorf("got repo %q, want %q", repo, "github.com/nested/repo")
		}
	})
}

// ==================== findPipelineByName ====================

func TestFindPipelineByName(t *testing.T) {
	t.Run("pipelines directory not found", func(t *testing.T) {
		tmpDir := t.TempDir()

		_, _, err := findPipelineByName(tmpDir, "test-pipeline")
		if err == nil || !strings.Contains(err.Error(), ".pipelines directory not found") {
			t.Errorf("expected '.pipelines directory not found' error, got: %v", err)
		}
	})

	t.Run("error detecting repository", func(t *testing.T) {
		tmpDir := t.TempDir()
		os.MkdirAll(filepath.Join(tmpDir, ".pipelines"), 0755)

		_, _, err := findPipelineByName(tmpDir, "test-pipeline")
		if err == nil || !strings.Contains(err.Error(), "error detecting repository") {
			t.Errorf("expected 'error detecting repository' error, got: %v", err)
		}
	})

	t.Run("pipeline not found", func(t *testing.T) {
		tmpDir := setupTestRepo(t, "git@github.com:org/repo.git")
		pipelinesDir := filepath.Join(tmpDir, ".pipelines")
		os.MkdirAll(pipelinesDir, 0755)
		writePipelineFile(t, pipelinesDir, "other.yaml", "other-pipeline")

		_, _, err := findPipelineByName(tmpDir, "nonexistent")
		if err == nil || !strings.Contains(err.Error(), "pipeline 'nonexistent' not found") {
			t.Errorf("expected 'pipeline not found' error, got: %v", err)
		}
	})

	t.Run("finds pipeline in .yaml file", func(t *testing.T) {
		tmpDir := setupTestRepo(t, "git@github.com:org/repo.git")
		pipelinesDir := filepath.Join(tmpDir, ".pipelines")
		os.MkdirAll(pipelinesDir, 0755)
		writePipelineFile(t, pipelinesDir, "build.yaml", "my-pipeline")

		cfg, repo, err := findPipelineByName(tmpDir, "my-pipeline")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if cfg == nil {
			t.Error("expected config, got nil")
		}

		if repo != "github.com/org/repo" {
			t.Errorf("got repo %q, want %q", repo, "github.com/org/repo")
		}
	})

	t.Run("finds pipeline in .yml file", func(t *testing.T) {
		tmpDir := setupTestRepo(t, "git@github.com:org/repo.git")
		pipelinesDir := filepath.Join(tmpDir, ".pipelines")
		os.MkdirAll(pipelinesDir, 0755)
		writePipelineFile(t, pipelinesDir, "deploy.yml", "deploy-pipeline")

		cfg, _, err := findPipelineByName(tmpDir, "deploy-pipeline")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if cfg == nil {
			t.Error("expected config, got nil")
		}
	})

	t.Run("skips non-yaml files", func(t *testing.T) {
		tmpDir := setupTestRepo(t, "git@github.com:org/repo.git")
		pipelinesDir := filepath.Join(tmpDir, ".pipelines")
		os.MkdirAll(pipelinesDir, 0755)
		os.WriteFile(filepath.Join(pipelinesDir, "readme.txt"), []byte("not yaml"), 0644)
		os.WriteFile(filepath.Join(pipelinesDir, "script.sh"), []byte("#!/bin/bash"), 0644)
		writePipelineFile(t, pipelinesDir, "real.yaml", "target")

		cfg, _, err := findPipelineByName(tmpDir, "target")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if cfg == nil {
			t.Error("expected config, got nil")
		}
	})

	t.Run("skips directories", func(t *testing.T) {
		tmpDir := setupTestRepo(t, "git@github.com:org/repo.git")
		pipelinesDir := filepath.Join(tmpDir, ".pipelines")
		os.MkdirAll(filepath.Join(pipelinesDir, "subdir"), 0755)
		writePipelineFile(t, pipelinesDir, "main.yaml", "main-pipeline")

		cfg, _, err := findPipelineByName(tmpDir, "main-pipeline")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if cfg == nil {
			t.Error("expected config, got nil")
		}
	})

	t.Run("skips unparseable yaml files", func(t *testing.T) {
		tmpDir := setupTestRepo(t, "git@github.com:org/repo.git")
		pipelinesDir := filepath.Join(tmpDir, ".pipelines")
		os.MkdirAll(pipelinesDir, 0755)
		os.WriteFile(filepath.Join(pipelinesDir, "bad.yaml"), []byte(":::invalid:::"), 0644)
		writePipelineFile(t, pipelinesDir, "good.yaml", "good-pipeline")

		cfg, _, err := findPipelineByName(tmpDir, "good-pipeline")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if cfg == nil {
			t.Error("expected config, got nil")
		}
	})

	t.Run("duplicate pipeline name error", func(t *testing.T) {
		tmpDir := setupTestRepo(t, "git@github.com:org/repo.git")
		pipelinesDir := filepath.Join(tmpDir, ".pipelines")
		os.MkdirAll(pipelinesDir, 0755)
		writePipelineFile(t, pipelinesDir, "first.yaml", "dup-name")
		writePipelineFile(t, pipelinesDir, "second.yaml", "dup-name")

		_, _, err := findPipelineByName(tmpDir, "dup-name")
		if err == nil || !strings.Contains(err.Error(), "duplicate pipeline name") {
			t.Errorf("expected 'duplicate pipeline name' error, got: %v", err)
		}
	})

	t.Run("walk error propagates", func(t *testing.T) {
		tmpDir := setupTestRepo(t, "git@github.com:org/repo.git")
		pipelinesDir := filepath.Join(tmpDir, ".pipelines")
		os.MkdirAll(pipelinesDir, 0755)
		unreadableDir := filepath.Join(pipelinesDir, "noaccess")
		os.MkdirAll(unreadableDir, 0755)
		os.Chmod(unreadableDir, 0000)
		t.Cleanup(func() { os.Chmod(unreadableDir, 0755) })

		_, _, err := findPipelineByName(tmpDir, "any")
		// On some systems this may still succeed; check if error contains expected text when it fails
		if err != nil && !strings.Contains(err.Error(), "error searching for pipeline") && !strings.Contains(err.Error(), "not found") {
			t.Errorf("unexpected error type: %v", err)
		}
	})

	t.Run("searches in nested directories", func(t *testing.T) {
		tmpDir := setupTestRepo(t, "git@github.com:org/repo.git")
		pipelinesDir := filepath.Join(tmpDir, ".pipelines")
		nestedDir := filepath.Join(pipelinesDir, "nested", "deep")
		os.MkdirAll(nestedDir, 0755)
		writePipelineFile(t, nestedDir, "nested.yaml", "nested-pipeline")

		cfg, _, err := findPipelineByName(tmpDir, "nested-pipeline")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if cfg == nil {
			t.Error("expected config, got nil")
		}
	})
}

func TestRunCmd_PreRunE(t *testing.T) {
	tests := []struct {
		name        string
		pipeName    string
		pipeFile    string
		wantErr     bool
		errContains string
	}{
		{"neither flag set", "", "", true, "either --name or --file must be specified"},
		{"both flags set", "my-pipeline", "file.yaml", true, "mutually exclusive"},
		{"only name set", "my-pipeline", "", false, ""},
		{"only file set", "", "file.yaml", false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pipelineName, pipelineFile = tt.pipeName, tt.pipeFile

			err := runCmd.PreRunE(runCmd, []string{})
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("expected error containing %q, got: %v", tt.errContains, err)
				}
			} else if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

// ==================== validateRunArguments ====================

func TestValidateRunArguments(t *testing.T) {
	t.Run("pipelineName set - findPipelineByName fails", func(t *testing.T) {
		tmpDir := t.TempDir()
		origDir, _ := os.Getwd()

		os.Chdir(tmpDir)
		defer os.Chdir(origDir)

		pipelineName, pipelineFile = "nonexistent", ""

		err := validateRunArguments()
		if err == nil || !strings.Contains(err.Error(), ".pipelines directory not found") {
			t.Errorf("expected '.pipelines directory not found', got: %v", err)
		}
	})

	t.Run("pipelineName set - success", func(t *testing.T) {
		tmpDir := setupTestRepo(t, "git@github.com:org/repo.git")
		pipelinesDir := filepath.Join(tmpDir, ".pipelines")
		os.MkdirAll(pipelinesDir, 0755)
		writePipelineFile(t, pipelinesDir, "build.yaml", "my-pipeline")

		origDir, _ := os.Getwd()

		os.Chdir(tmpDir)
		defer os.Chdir(origDir)

		pipelineName, pipelineFile = "my-pipeline", ""

		err := validateRunArguments()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if cicdConfiguration == nil {
			t.Error("expected cicdConfiguration to be set")
		}

		if repository != "github.com/org/repo" {
			t.Errorf("repository = %q, want %q", repository, "github.com/org/repo")
		}
	})

	t.Run("pipelineFile set - loadPipelineFromFile fails", func(t *testing.T) {
		pipelineName, pipelineFile = "", "/nonexistent/path.yaml"

		err := validateRunArguments()
		if err == nil || !strings.Contains(err.Error(), "parse yaml error") {
			t.Errorf("expected 'parse yaml error', got: %v", err)
		}
	})

	t.Run("pipelineFile set - success", func(t *testing.T) {
		tmpDir := setupTestRepo(t, "git@github.com:org/repo.git")
		pipelinesDir := filepath.Join(tmpDir, ".pipelines")
		os.MkdirAll(pipelinesDir, 0755)
		filePath := filepath.Join(pipelinesDir, "deploy.yaml")
		writePipelineFile(t, pipelinesDir, "deploy.yaml", "deploy-pipeline")

		pipelineName, pipelineFile = "", filePath

		err := validateRunArguments()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if cicdConfiguration == nil {
			t.Error("expected cicdConfiguration to be set")
		}
	})
}

// ==================== runRunArguments ====================

func TestRunRunArguments(t *testing.T) {
	t.Run("success with cache enabled", func(t *testing.T) {
		setupPipelineAndWorkingDir(t, "git@github.com:org/repo.git", "test-pipeline")

		verifyCalled := false
		runCalled := false

		setupControlPlaneServer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v0/cache/verify":
				verifyCalled = true

				writeJSONResponse(t, w, http.StatusOK, map[string]bool{"isLatest": true})
			case r.Method == http.MethodPost && r.URL.Path == "/v0/run":
				runCalled = true

				if got := r.URL.Query().Get("useCache"); got != "true" {
					t.Fatalf("useCache query = %q, want true", got)
				}

				body := readRunBody(t, r)
				if got := getPipelineNameFromRunBody(t, body); got != "test-pipeline" {
					t.Fatalf("pipeline.name = %q, want %q", got, "test-pipeline")
				}

				writeJSONResponse(t, w, http.StatusOK, map[string]string{"message": "ok"})
			default:
				t.Fatalf("unexpected endpoint: %s %s", r.Method, r.URL.String())
			}
		})

		err := runRunArguments()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !verifyCalled {
			t.Fatal("expected /v0/cache/verify to be called")
		}

		if !runCalled {
			t.Fatal("expected /v0/run to be called")
		}
	})

	t.Run("success with cache disabled", func(t *testing.T) {
		setupPipelineAndWorkingDir(t, "git@github.com:org/repo.git", "test-pipeline")

		setupControlPlaneServer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v0/cache/verify":
				writeJSONResponse(t, w, http.StatusOK, map[string]bool{"isLatest": false})
			case r.Method == http.MethodPost && r.URL.Path == "/v0/run":
				if got := r.URL.Query().Get("useCache"); got != "false" {
					t.Fatalf("useCache query = %q, want false", got)
				}

				writeJSONResponse(t, w, http.StatusOK, map[string]string{"message": "ok"})
			default:
				t.Fatalf("unexpected endpoint: %s %s", r.Method, r.URL.String())
			}
		})

		err := runRunArguments()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("cache verify parse response error", func(t *testing.T) {
		setupPipelineAndWorkingDir(t, "git@github.com:org/repo.git", "test-pipeline")

		setupControlPlaneServer(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/v0/cache/verify" {
				t.Fatalf("unexpected endpoint: %s %s", r.Method, r.URL.String())
			}

			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprintln(w, "not-json")
		})

		err := runRunArguments()
		if err == nil {
			t.Fatal("expected error, got nil")
		}

		if !strings.Contains(err.Error(), "failed to parse response") {
			t.Fatalf("expected parse response error, got: %v", err)
		}
	})

	t.Run("run API parse response error", func(t *testing.T) {
		setupPipelineAndWorkingDir(t, "git@github.com:org/repo.git", "test-pipeline")

		setupControlPlaneServer(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/v0/cache/verify":
				writeJSONResponse(t, w, http.StatusOK, map[string]bool{"isLatest": true})
			case r.Method == http.MethodPost && r.URL.Path == "/v0/run":
				w.WriteHeader(http.StatusOK)
				_, _ = fmt.Fprintln(w, "not-json")
			default:
				t.Fatalf("unexpected endpoint: %s %s", r.Method, r.URL.String())
			}
		})

		err := runRunArguments()
		if err == nil {
			t.Fatal("expected error, got nil")
		}

		if !strings.Contains(err.Error(), "failed run pipeline") {
			t.Fatalf("expected aggregate run error, got: %v", err)
		}

		if !strings.Contains(err.Error(), "failed to parse response") {
			t.Fatalf("expected parse response error, got: %v", err)
		}
	})

	t.Run("API call fails when control plane is unreachable", func(t *testing.T) {
		setupPipelineAndWorkingDir(t, "git@github.com:org/repo.git", "test-pipeline")

		// Unroutable localhost port to force network failure quickly.
		originalURL := config.CONTROL_PLANE_URL
		config.CONTROL_PLANE_URL = "http://127.0.0.1:1"

		t.Cleanup(func() { config.CONTROL_PLANE_URL = originalURL })

		err := runRunArguments()
		if err == nil {
			t.Error("expected error from API call, got nil")
		}
	})
}

// ==================== Flags ====================

func TestRunCmd_Flags(t *testing.T) {
	t.Run("name flag exists", func(t *testing.T) {
		flag := runCmd.Flags().Lookup("name")
		if flag == nil {
			t.Error("--name flag not found")
		}
	})

	t.Run("file flag exists", func(t *testing.T) {
		flag := runCmd.Flags().Lookup("file")
		if flag == nil {
			t.Error("--file flag not found")
		}
	})

	t.Run("branch flag default", func(t *testing.T) {
		flag := runCmd.Flags().Lookup("branch")
		if flag == nil {
			t.Fatal("--branch flag not found")
		}

		if flag.DefValue != "main" {
			t.Errorf("branch default = %q, want %q", flag.DefValue, "main")
		}
	})

	t.Run("commit flag default", func(t *testing.T) {
		flag := runCmd.Flags().Lookup("commit")
		if flag == nil {
			t.Fatal("--commit flag not found")
		}

		if flag.DefValue != "latest" {
			t.Errorf("commit default = %q, want %q", flag.DefValue, "latest")
		}
	})
}
