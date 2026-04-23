//go:build !test

package app

import (
	"cicd/cli/cmd"
	"cicd/cli/internal/config"
)

type App struct {
	Env config.EnvConfig
}

func NewApp(env config.EnvConfig) (*App, error) {
	return &App{
		Env: env,
	}, nil
}

func (a *App) Run() {
	cmd.Execute()
}
