package config

type EnvConfig struct {
	Port           string `env:"PORT"`
	GithubToken    string `env:"GITHUB_TOKEN" env-required:"true"`
	LogLevel       string `env:"LOG_LEVEL"`
	BrokerUrl      string `env:"BROKER_URL"`
	MinioUrl       string `env:"MINIO_URL"`
	RedisUrl      string `env:"REDIS_URL"`
	RedisPassword string `env:"REDIS_PASSWORD"`
}
