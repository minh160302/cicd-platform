package github

import (
	"cicd/cli/internal/model"
	"slices"
	"strings"

	"fmt"

	"github.com/go-git/go-billy/v6/memfs"
	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/transport/http"
	"github.com/go-git/go-git/v6/storage/memory"
	"gopkg.in/yaml.v3"
)

type GitHubImpl struct {
	GitHubToken string
}

// FetchCICDConfig implements [IGit].
// Clone repository in memory, get all .yaml files in .pipelines folder
// Then match with the input array
func (g *GitHubImpl) FetchCICDConfig(repository string, branch string, pipelines []string) ([]*model.CICDConfig, string, error) {
	// Clone into memory, no disk writes
	r, err := git.Clone(memory.NewStorage(), memfs.New(), &git.CloneOptions{
		URL:           fmt.Sprintf("https://%s.git", repository),
		ReferenceName: plumbing.NewBranchReferenceName(branch),
		SingleBranch:  true,
		Depth:         1,
		Auth: &http.BasicAuth{
			Username: "minh160302",
			Password: g.GitHubToken,
		},
	})
	if err != nil {
		return nil, "", fmt.Errorf("failed to clone %s@%s: %w", repository, branch, err)
	}

	// Get the worktree to access files
	w, err := r.Worktree()
	if err != nil {
		return nil, "", err
	}

	// Read all files in .pipelines folder
	infos, err := w.Filesystem.ReadDir(".pipelines")
	if err != nil {
		return nil, "", fmt.Errorf("failed to read .pipelines folder: %w", err)
	}

	configs := make([]*model.CICDConfig, 0)

	for _, info := range infos {
		if info.IsDir() || (!strings.HasSuffix(info.Name(), ".yml") && !strings.HasSuffix(info.Name(), ".yaml")) {
			continue
		}

		f, err := w.Filesystem.Open(".pipelines/" + info.Name())
		if err != nil {
			return nil, "", fmt.Errorf("failed to open %s: %w", info.Name(), err)
		}

		var config model.CICDConfig
		if err := yaml.NewDecoder(f).Decode(&config); err != nil {
			_ = f.Close()
			return nil, "", fmt.Errorf("failed to parse %s: %w", info.Name(), err)
		}

		_ = f.Close()

		if slices.Contains(pipelines, config.Pipeline.Value.Name.Value) {
			configs = append(configs, &config)
		}
	}

	ref, err := r.Head()
	if err != nil {
		return nil, "", fmt.Errorf("failed to get HEAD: %w", err)
	}

	commitHash := ref.Hash().String()

	return configs, commitHash, nil
}
