package config

type EnvConfig struct {
	AppDomain string `env:"APP_DOMAIN" env-required:"true"`
}
