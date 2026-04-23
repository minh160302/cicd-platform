package cache

import (
	"cicd/control-plane/internal/models"
	"context"
	"testing"
)

func TestVerifyCachedLatestCommit(t *testing.T) {
	body := models.CacheVerifyRequestBody{
		Repository: "myrepo",
		Branch:     "main",
		Pipeline:   "build",
		Commit:     "abc123",
	}
	key := GeneratePipelineKey(body.Repository, body.Branch, body.Pipeline)

	t.Run("match", func(t *testing.T) {
		mc := NewMockCache()
		mc.GetResults[key] = GetResult{Val: "abc123"}

		ok, err := VerifyCachedLatestCommit(context.Background(), mc, body)
		if err != nil || !ok {
			t.Fatalf("expected true, got %v, %v", ok, err)
		}
	})

	t.Run("mismatch", func(t *testing.T) {
		mc := NewMockCache()
		mc.GetResults[key] = GetResult{Val: "other"}

		ok, err := VerifyCachedLatestCommit(context.Background(), mc, body)
		if err != nil || ok {
			t.Fatalf("expected false, got %v, %v", ok, err)
		}
	})
}
