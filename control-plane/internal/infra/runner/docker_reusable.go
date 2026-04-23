package runner

import (
	"cicd/control-plane/internal/config"
	"cicd/control-plane/internal/models"
	"cicd/control-plane/internal/utils"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/client"
)

var _ IRunner = (*ReusableDockerClient)(nil)

type ReusableDockerClient struct {
	Client  *client.Client
	Context context.Context
	Env     WorkerEnv
}

func NewReusableDockerClient(ctx context.Context, env WorkerEnv) (*ReusableDockerClient, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}

	return &ReusableDockerClient{
		Client:  cli,
		Context: ctx,
		Env:     env,
	}, nil
}

// Create implements [IRunner].
// Creates a generic long-running worker container.
func (d *ReusableDockerClient) Create() (string, error) {
	workerName := fmt.Sprintf("worker_%s", utils.ShortUUID())

	slog.Debug(fmt.Sprintf("WORKER NAME: %s", workerName))

	workerEnvVars, err := parseWorkerEnvVars(d.Env)
	if err != nil {
		return "", err
	}

	slog.Debug(fmt.Sprintf("Pulling %s...", config.WorkerImage))

	reader, err := d.Client.ImagePull(d.Context, config.WorkerImage, image.PullOptions{})
	if err != nil {
		return "", fmt.Errorf("pull image: %w", err)
	}

	_, _ = io.Copy(io.Discard, reader)
	_ = reader.Close()

	// Sleep infinity to keep container alive
	resp, err := d.Client.ContainerCreate(d.Context,
		&container.Config{
			Image:      config.WorkerImage,
			WorkingDir: "/workspace",
			Env:        workerEnvVars,
			Entrypoint: []string{"sleep", "infinity"},
		},
		&container.HostConfig{
			Mounts: []mount.Mount{{
				Type:   mount.TypeBind,
				Source: "/var/run/docker.sock",
				Target: "/var/run/docker.sock",
			}, {
				Type:   mount.TypeBind,
				Source: "/tmp",
				Target: "/tmp",
			}},
		}, nil, nil, workerName,
	)
	if err != nil {
		return "", fmt.Errorf("create container: %w", err)
	}

	// Start the container immediately so it's ready for exec
	if err := d.Client.ContainerStart(d.Context, resp.ID, container.StartOptions{}); err != nil {
		// Cleanup on failure
		_ = d.Client.ContainerRemove(d.Context, resp.ID, container.RemoveOptions{Force: true})
		return "", fmt.Errorf("start container: %w", err)
	}

	slog.Debug(fmt.Sprintf("Worker created and running: %s (%s)", workerName, resp.ID[:12]))

	return resp.ID, nil
}

// Run implements [IRunner].
// Injects and executes a job in an existing worker container.
func (d *ReusableDockerClient) Run(workerID string, job models.Job, repository, branch, commit, pipelineName, stageName string) error {
	payload, err := constructWorkerPayload(job, repository, branch, commit, pipelineName, stageName)
	if err != nil {
		return fmt.Errorf("construct payload: %w", err)
	}

	// Create exec instance
	execConfig := container.ExecOptions{
		Cmd:          []string{"/root/app", payload},
		AttachStdout: true,
		AttachStderr: true,
		WorkingDir:   "/workspace",
	}

	execResp, err := d.Client.ContainerExecCreate(d.Context, workerID, execConfig)
	if err != nil {
		return fmt.Errorf("exec create: %w", err)
	}

	// Start exec
	attachResp, err := d.Client.ContainerExecAttach(d.Context, execResp.ID, container.ExecAttachOptions{})
	if err != nil {
		return fmt.Errorf("exec attach: %w", err)
	}
	defer attachResp.Close()

	// Wait for completion by reading output
	_, _ = io.Copy(os.Stdout, attachResp.Reader)

	// Check exit code
	inspectResp, err := d.Client.ContainerExecInspect(d.Context, execResp.ID)
	if err != nil {
		return fmt.Errorf("exec inspect: %w", err)
	}

	if inspectResp.ExitCode != 0 {
		return fmt.Errorf("job exited with code %d", inspectResp.ExitCode)
	}

	return nil
}

// Delete implements [IRunner].
func (d *ReusableDockerClient) Delete(workerID string) error {
	if workerID != "" {
		return d.Client.ContainerRemove(d.Context, workerID, container.RemoveOptions{Force: true})
	}

	return nil
}

// ReadLogs implements [IRunner].
//
//nolint:errcheck
func (d *ReusableDockerClient) ReadLogs(workerID string) error {
	out, err := d.Client.ContainerLogs(d.Context, workerID, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
	})
	if err != nil {
		return err
	}
	defer out.Close()

	fmt.Println("--- Output ---")
	// TODO: send these logs to Loki
	// _, _ = io.Copy(os.Stdout, out)

	return nil
}

// WaitForCompletion implements [IRunner].
func (d *ReusableDockerClient) WaitForCompletion(workerId string) error {
	return nil
}
