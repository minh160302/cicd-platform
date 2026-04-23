package utils

import (
	"cicd/cli/internal/model"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFolderExists(t *testing.T) {
	tempDir := t.TempDir()

	t.Run("existing directory returns true", func(t *testing.T) {
		if !FolderExists(tempDir) {
			t.Error("expected true for existing directory")
		}
	})

	t.Run("non-existing path returns false", func(t *testing.T) {
		if FolderExists("/path/that/does/not/exist") {
			t.Error("expected false for non-existing path")
		}
	})

	t.Run("file path returns false", func(t *testing.T) {
		tempFile := filepath.Join(tempDir, "testfile.txt")

		err := os.WriteFile(tempFile, []byte("test"), 0644)
		if err != nil {
			t.Fatal(err)
		}

		if FolderExists(tempFile) {
			t.Error("expected false for file path")
		}
	})
}

func TestFileExists(t *testing.T) {
	tempDir := t.TempDir()

	t.Run("existing file returns true", func(t *testing.T) {
		tempFile := filepath.Join(tempDir, "testfile.txt")

		err := os.WriteFile(tempFile, []byte("test"), 0644)
		if err != nil {
			t.Fatal(err)
		}

		if !FileExists(tempFile) {
			t.Error("expected true for existing file")
		}
	})

	t.Run("non-existing path returns false", func(t *testing.T) {
		if FileExists("/path/that/does/not/exist") {
			t.Error("expected false for non-existing path")
		}
	})

	t.Run("directory path returns false", func(t *testing.T) {
		if FileExists(tempDir) {
			t.Error("expected false for directory path")
		}
	})
}

func TestParseFile(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr string
		check   func(*testing.T, *model.CICDConfig)
	}{
		{
			name:    "valid with stages",
			content: "stages:\n  - deploy\n  - release",
			check: func(t *testing.T, cfg *model.CICDConfig) {
				if len(cfg.Stages.Value) != 2 || cfg.Stages.Value[0] != "deploy" {
					t.Errorf("unexpected stages: %v", cfg.Stages.Value)
				}
			},
		},
		{
			name:    "default stages",
			content: "jobs: {}",
			check: func(t *testing.T, cfg *model.CICDConfig) {
				want := []string{"build", "test", "docs"}
				if len(cfg.Stages.Value) != 3 {
					t.Fatalf("expected %v, got %v", want, cfg.Stages.Value)
				}

				for i, s := range want {
					if cfg.Stages.Value[i] != s {
						t.Errorf("stages[%d] = %q, want %q", i, cfg.Stages.Value[i], s)
					}
				}
			},
		},
		{
			name:    "invalid yaml",
			content: "stages: [unclosed",
			wantErr: "parsing config",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(f, []byte(tt.content), 0644); err != nil {
				t.Fatal(err)
			}

			cfg, err := ParseFile(f)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("expected error containing %q, got %v", tt.wantErr, err)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			tt.check(t, cfg)
		})
	}

	t.Run("file not found", func(t *testing.T) {
		_, err := ParseFile("/nonexistent/path.yaml")
		if err == nil || !strings.Contains(err.Error(), "reading config") {
			t.Errorf("expected reading error, got %v", err)
		}
	})
}
