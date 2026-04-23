package config

type EnvConfig struct {
	AppDomain      string `env:"APP_DOMAIN" env-required:"true"`
	GitHubToken    string `env:"GITHUB_TOKEN" env-required:"true"`
	MinioUrl       string `env:"MINIO_URL"`
	MinioAccessKey string `env:"MINIO_ACCESS_KEY"`
	MinioSecretKey string `env:"MINIO_SECRET_KEY"`
	MinioBucket    string `env:"MINIO_BUCKET"`
}
