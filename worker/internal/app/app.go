//go:build !test

package app

import (
	"cicd/worker/internal/config"
	"cicd/worker/internal/infra/git"
	"cicd/worker/internal/infra/runner"
	"cicd/worker/internal/infra/storage"
	"cicd/worker/internal/models"
	"context"
	"fmt"

	"github.com/docker/docker/client"
)

type App struct {
	Env          config.EnvConfig
	GitHubClient git.IGit
	Runner       runner.IRunner
}

func NewApp(env config.EnvConfig) (*App, error) {
	ctx := context.Background()

	dockerClient, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		panic(fmt.Sprintf("docker client: %s", err.Error()))
	}

	githubClient := git.GitHubClient{
		GitHubToken: env.GitHubToken,
	}

	minioStorage, err := storage.NewMinIOStorage(ctx, storage.MinIOConfig{
		Endpoint:  env.MinioUrl,
		AccessKey: env.MinioAccessKey,
		SecretKey: env.MinioSecretKey,
		Bucket:    env.MinioBucket,
		UseSSL:    false,
	})
	if err != nil {
		panic(fmt.Sprintf("minio client: %s", err.Error()))
	}

	runner := runner.DockerClient{
		Context: ctx,
		Client:  dockerClient,
		Storage: minioStorage,
	}

	return &App{
		Env:          env,
		GitHubClient: &githubClient,
		Runner:       &runner,
	}, nil
}

func (a *App) Run(payload models.WorkerPayload) error {
	var err error

	repoDir, err := a.GitHubClient.CloneRepository(payload.Repository, payload.Branch, payload.Commit)
	if err != nil {
		return fmt.Errorf("error while cloning repository: %s", err.Error())
	}

	runnerId, err := a.Runner.Create(repoDir, payload)
	if err != nil {
		return err
	}

	err = a.Runner.Run(runnerId, payload)
	if err != nil {
		return err
	}

	return nil
}
