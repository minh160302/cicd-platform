package cache

import (
	"cicd/control-plane/internal/models"
	"context"
	"errors"
)

func VerifyCachedLatestCommit(ctx context.Context, c ICache, body models.CacheVerifyRequestBody) (bool, error) {
	pipelineKey := GeneratePipelineKey(body.Repository, body.Branch, body.Pipeline)

	cachedLatestCommit, err := c.Get(ctx, pipelineKey)
	if err != nil && !errors.Is(err, ErrKeyNotFound) {
		return false, err
	}

	return cachedLatestCommit == body.Commit, nil
}
