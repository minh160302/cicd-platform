//go:build !test

package config

func ReadEnv() EnvConfig {
	var envConfig EnvConfig
	return envConfig
}
