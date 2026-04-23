//go:build !test

package config

import (
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

func ReadEnv() EnvConfig {
	envConfig := EnvConfig{
		AppDomain:      "local",
		GitHubToken:    "",
		MinioUrl:       "localhost:9000",
		MinioAccessKey: "minioadmin",
		MinioSecretKey: "minioadmin",
		MinioBucket:    "artifacts",
	}

	if _, err := os.Stat(".env"); err == nil {
		if err := cleanenv.ReadConfig(".env", &envConfig); err != nil {
			log.Fatal(err)
		}
	} else {
		if err := cleanenv.ReadEnv(&envConfig); err != nil {
			log.Fatal(err)
		}
	}

	return envConfig
}
