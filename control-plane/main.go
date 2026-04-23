//go:build !test

package main

import (
	"cicd/control-plane/internal/app"
	"cicd/control-plane/internal/config"
	"log"
)

func main() {
	log.Println("Start initializing app...")

	envConfig := config.ReadEnv()

	newApp, err := app.NewApp(envConfig)
	if err != nil {
		log.Fatalf("Error while initializing app: %s", err)
	}

	newApp.Run()
}
