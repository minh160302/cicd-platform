//go:build !test

package main

import (
	"cicd/cli/internal/app"
	"cicd/cli/internal/config"
	"log"
)

func main() {
	var err error

	var newApp *app.App

	var envConfig = config.ReadEnv()

	newApp, err = app.NewApp(envConfig)
	if err != nil {
		log.Fatalf("Error while initializing app: %s", err)
	}

	newApp.Run()
}
