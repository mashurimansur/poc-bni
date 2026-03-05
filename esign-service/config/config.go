package config

import (
	"os"
)

type Config struct {
	AppPort string
	AppEnv  string
	AppName string
}

func Load(serviceName string) *Config {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8084"
	}
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}
	return &Config{
		AppPort: port,
		AppEnv:  env,
		AppName: serviceName,
	}
}
