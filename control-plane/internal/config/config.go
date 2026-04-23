//go:build !test

package config

import (
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

func ReadEnv() EnvConfig {
	envConfig := EnvConfig{
		Port:           "8080",
		GithubToken:    "",
		LogLevel:       "INFO",
		BrokerUrl:      "amqp://guest:guest@localhost:5672",
		MinioUrl:       "localhost:9000",
		RedisUrl:      "localhost:6379",
		RedisPassword: "",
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
