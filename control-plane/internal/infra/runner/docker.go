package runner

import (
	"cicd/control-plane/internal/config"
	"cicd/control-plane/internal/models"
	"cicd/control-plane/internal/utils"
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/client"
)

var _ IRunner = (*DockerClient)(nil)

type DockerClient struct {
	Client  *client.Client
	Context context.Context
	Env     WorkerEnv
}

func NewDockerClient(ctx context.Context, env WorkerEnv) (*DockerClient, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}

	return &DockerClient{
		Client:  cli,
		Context: ctx,
		Env:     env,
	}, nil
}

// Create implements [IRunner].
func (d *DockerClient) Create() (string, error) {
	slog.Debug(fmt.Sprintf("Pulling %s...", config.WorkerImage))

	reader, err := d.Client.ImagePull(d.Context, config.WorkerImage, image.PullOptions{})
	if err != nil {
		return "", fmt.Errorf("pull image: %w", err)
	}

	_, _ = io.Copy(io.Discard, reader)
	_ = reader.Close()

	return utils.ShortUUID(), nil
}

// Run implements [IRunner].
func (d *DockerClient) Run(workerId string, job models.Job, repository, branch, commit, pipelineName, stageName string) error {
	payload, err := constructWorkerPayload(job, repository, branch, commit, pipelineName, stageName)
	if err != nil {
		return err
	}

	workerEnvVars, err := parseWorkerEnvVars(d.Env)
	if err != nil {
		return err
	}

	resp, err := d.Client.ContainerCreate(d.Context,
		&container.Config{
			Image:      config.WorkerImage,
			WorkingDir: "/workspace",
			Cmd:        []string{payload},
			Env:        workerEnvVars,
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
		}, nil, nil, workerId,
	)
	if err != nil {
		return fmt.Errorf("create container: %w", err)
	}

	slog.Debug(fmt.Sprintf("Container created: %s (%s)", workerId, resp.ID[:12]))

	if err := d.Client.ContainerStart(d.Context, workerId, container.StartOptions{}); err != nil {
		if removeErr := d.Client.ContainerRemove(d.Context, resp.ID, container.RemoveOptions{Force: true}); removeErr != nil {
			slog.Error("failed to remove container after start failure", "workerId", workerId, "containerID", resp.ID, "error", removeErr)
		}

		return fmt.Errorf("start: %w", err)
	}

	statusCh, errCh := d.Client.ContainerWait(d.Context, workerId, container.WaitConditionNotRunning)
	select {
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("wait: %w", err)
		}
	case status := <-statusCh:
		if status.StatusCode != 0 {
			_ = d.ReadLogs(workerId)
			return fmt.Errorf("container exited with code %d", status.StatusCode)
		}
	}

	return d.ReadLogs(workerId)
}

// Delete implements [IRunner].
func (d *DockerClient) Delete(workerId string) error {
	if workerId == "" {
		return nil
	}

	return d.Client.ContainerRemove(d.Context, workerId, container.RemoveOptions{Force: true})
}

// ReadLogs implements [IRunner].
//
//nolint:errcheck
func (d *DockerClient) ReadLogs(workerId string) error {
	out, err := d.Client.ContainerLogs(d.Context, workerId, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
	})
	if err != nil {
		return err
	}
	defer out.Close()

	fmt.Println("--- Output ---")
	// TODO: send these logs to Loki

	return nil
}

// WaitForCompletion implements [IRunner].
func (d *DockerClient) WaitForCompletion(workerId string) error {
	return nil
}
