//go:build !test

package main

import (
	"cicd/worker/internal/app"
	"cicd/worker/internal/config"
	"cicd/worker/internal/models"
	"encoding/json"
	"log"
	"os"
)

var argumentsCount = 1

func main() {
	log.Println("Start initializing worker...")

	var err error

	var newApp *app.App

	var envConfig = config.ReadEnv()

	newApp, err = app.NewApp(envConfig)
	if err != nil {
		log.Fatalf("Error while initializing app: %s", err)
	}

	if len(os.Args) != argumentsCount+1 {
		log.Fatalf("Must take exactly one argument")
	}

	var payload models.WorkerPayload
	if err := json.Unmarshal([]byte(os.Args[1]), &payload); err != nil {
		log.Fatalf("Error parsing payload: %s", err)
	}

	log.Printf("Payload: %+v", payload)

	err = newApp.Run(payload)
	if err != nil {
		log.Fatalf("Error during job execution: %s", err)
	}
}
