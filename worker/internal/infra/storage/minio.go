package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIOConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	UseSSL    bool
	Region    string // optional, defaults to "us-west-2"
}

type MinIOStorage struct {
	client *minio.Client
	bucket string
}

var _ IStorage = (*MinIOStorage)(nil)

// NewMinIOStorage creates a new MinIO-backed storage and ensures the bucket exists.
func NewMinIOStorage(ctx context.Context, cfg MinIOConfig) (*MinIOStorage, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, fmt.Errorf("minio client: %w", err)
	}

	exists, err := client.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("check bucket: %w", err)
	}

	if !exists {
		region := cfg.Region
		if region == "" {
			region = "us-west-2"
		}

		if err := client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{Region: region}); err != nil {
			return nil, fmt.Errorf("create bucket: %w", err)
		}
	}

	return &MinIOStorage{client: client, bucket: cfg.Bucket}, nil
}

// Upload implements [IStorage].
func (m *MinIOStorage) Upload(ctx context.Context, key string, r io.Reader) (*ArtifactMeta, error) {
	// Tee the reader to compute checksum while uploading.
	h := sha256.New()
	tee := io.TeeReader(r, h)

	info, err := m.client.PutObject(ctx, m.bucket, key, tee, -1, minio.PutObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("upload %s: %w", key, err)
	}

	return &ArtifactMeta{
		URI:      fmt.Sprintf("s3://%s/%s", m.bucket, key),
		Checksum: "sha256:" + hex.EncodeToString(h.Sum(nil)),
		Size:     info.Size,
	}, nil
}

// Download implements [IStorage].
func (m *MinIOStorage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	obj, err := m.client.GetObject(ctx, m.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", key, err)
	}

	// Verify the object is accessible by reading its stat.
	if _, err := obj.Stat(); err != nil {
		_ = obj.Close()
		return nil, fmt.Errorf("stat %s: %w", key, err)
	}

	return obj, nil
}

// Delete implements [IStorage].
func (m *MinIOStorage) Delete(ctx context.Context, key string) error {
	err := m.client.RemoveObject(ctx, m.bucket, key, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("delete %s: %w", key, err)
	}

	return nil
}

// Exists implements [IStorage].
func (m *MinIOStorage) Exists(ctx context.Context, key string) (bool, error) {
	_, err := m.client.StatObject(ctx, m.bucket, key, minio.StatObjectOptions{})
	if err != nil {
		resp := minio.ToErrorResponse(err)
		if resp.Code == "NoSuchKey" {
			return false, nil
		}

		return false, fmt.Errorf("exists %s: %w", key, err)
	}

	return true, nil
}
