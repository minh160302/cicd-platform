//go:build !test

package git

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	github "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
)

var _ IGit = (*GitHubClient)(nil)

type GitHubClient struct {
	GitHubToken string
}

// Clones a git repository to a local temporary directory and returns the path
func (g *GitHubClient) CloneRepository(repository, branch, commit string) (string, error) {
	repoURL := "https://" + repository + ".git"

	cloneDir, err := os.MkdirTemp("", "repo-clone-")
	if err != nil {
		return "", fmt.Errorf("create temp dir: %w", err)
	}

	opts := &github.CloneOptions{
		URL:      repoURL,
		Progress: os.Stdout,
		Depth:    1,
		Auth: &http.BasicAuth{
			Username: "x-access-token",
			Password: g.GitHubToken,
		},
	}

	log.Printf("Cloning %s to %s...\n", repoURL, cloneDir)

	_, err = github.PlainClone(cloneDir, false, opts)
	if err != nil {
		cloneErr := err

		if rmErr := os.RemoveAll(cloneDir); rmErr != nil {
			return "", fmt.Errorf("remove path: %w", rmErr)
		}

		return "", fmt.Errorf("clone: %w", cloneErr)
	}

	absPath, _ := filepath.Abs(cloneDir)

	return absPath, nil
}
