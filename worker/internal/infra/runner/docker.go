//go:build !test

package runner

import (
	"cicd/worker/internal/infra/storage"
	"cicd/worker/internal/models"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/client"
)

var _ IRunner = (*DockerClient)(nil)

type DockerClient struct {
	Client  *client.Client
	Context context.Context
	Storage storage.IStorage
}

// Create implements [IRunner].
func (d *DockerClient) Create(repoDir string, payload models.WorkerPayload) (string, error) {
	imgName := payload.Configuration.Job.Image
	scripts := payload.Configuration.Job.Script

	// Pull image
	log.Printf("Pulling %s...\n", imgName)

	reader, err := d.Client.ImagePull(d.Context, imgName, image.PullOptions{})
	if err != nil {
		return "", fmt.Errorf("pull image: %w", err)
	}

	_, _ = io.Copy(io.Discard, reader)
	_ = reader.Close()

	// Build command: run scripts sequentially with sh -c
	var cmd []string

	if len(scripts) > 0 {
		// Join scripts with && to run sequentially, stop on failure
		var script strings.Builder

		for i, s := range scripts {
			if i > 0 {
				script.WriteString(" && ")
			}

			script.WriteString(s)
		}

		cmd = []string{"sh", "-c", script.String()}
	}

	// Create container
	resp, err := d.Client.ContainerCreate(d.Context,
		&container.Config{
			Image:      imgName,
			Cmd:        cmd,
			WorkingDir: "/workspace",
		},
		&container.HostConfig{
			Mounts: []mount.Mount{{
				Type:   mount.TypeBind,
				Source: repoDir,
				Target: "/workspace",
			}},
			NetworkMode:  "host",
			CgroupnsMode: "host",
		}, nil, nil, "")
	if err != nil {
		return "", fmt.Errorf("create container: %w", err)
	}

	log.Printf("Container created: %s\n", resp.ID[:12])

	return resp.ID, nil
}

// Delete implements [IRunner].
func (d *DockerClient) Delete(containerId string, repoDir string) error {
	if containerId != "" {
		return d.Client.ContainerRemove(d.Context, containerId, container.RemoveOptions{Force: true})
	}

	if repoDir != "" {
		return os.RemoveAll(repoDir)
	}

	return nil
}

// ReadLogs implements [IRunner].
// Upload logs to MinIO
// nolint:errcheck
func (d *DockerClient) ReadLogs(containerId string, payload models.WorkerPayload) error {
	out, err := d.Client.ContainerLogs(d.Context, containerId, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
	})
	if err != nil {
		return err
	}
	defer out.Close()

	log.Println("--- Output ---")

	storageLocation := fmt.Sprintf("%s/%s/%s", payload.Repository, payload.Branch, payload.Configuration.Pipeline)
	tee := io.TeeReader(out, os.Stdout)

	_, err = d.Storage.Upload(d.Context, fmt.Sprintf("%s/logs/%s.log", storageLocation, payload.Configuration.Job.Name), tee)

	return err
}

// Run implements [IRunner].
func (d *DockerClient) Run(containerId string, payload models.WorkerPayload) error {
	// Start
	if err := d.Client.ContainerStart(d.Context, containerId, container.StartOptions{}); err != nil {
		return fmt.Errorf("start: %w", err)
	}

	// Wait for completion
	statusCh, errCh := d.Client.ContainerWait(d.Context, containerId, container.WaitConditionNotRunning)
	select {
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("wait: %w", err)
		}
	case status := <-statusCh:
		if status.StatusCode != 0 {
			err := d.ReadLogs(containerId, payload)
			if err != nil {
				return fmt.Errorf("failed when reading container logs: %s", err.Error())
			}

			return fmt.Errorf("container exited with code %d", status.StatusCode)
		}
	}

	err := d.ReadLogs(containerId, payload)
	if err != nil {
		return fmt.Errorf("failed when reading container logs: %s", err.Error())
	}

	return nil
}
