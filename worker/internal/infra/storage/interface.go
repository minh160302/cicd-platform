package storage

import (
	"context"
	"io"
)

// ArtifactMeta holds metadata about a stored artifact.
type ArtifactMeta struct {
	URI      string // location in storage
	Checksum string // e.g. "sha256:abcdef..."
	Size     int64
}

// Storage handles artifact upload and download to external storage.
type IStorage interface {
	// Upload reads from r and stores the artifact at the given key.
	// Returns metadata including the URI and checksum of the stored artifact.
	Upload(ctx context.Context, key string, r io.Reader) (*ArtifactMeta, error)

	// Download retrieves an artifact by key. The caller must close the reader.
	Download(ctx context.Context, key string) (io.ReadCloser, error)

	// Delete removes an artifact from storage.
	Delete(ctx context.Context, key string) error

	// Exists checks whether an artifact exists at the given key.
	Exists(ctx context.Context, key string) (bool, error)
}
