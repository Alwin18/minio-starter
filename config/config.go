package config

import (
	"os"

	log "github.com/sirupsen/logrus"
)

type Config struct {
	ServerPort     string
	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
}

func LoadEnv() (*Config, error) {
	config := &Config{}
	envVars := map[string]*string{
		"SERVER_PORT":      &config.ServerPort,
		"MINIO_ENDPOINT":   &config.MinioEndpoint,
		"MINIO_ACCESS_KEY": &config.MinioAccessKey,
		"MINIO_SECRET_KEY": &config.MinioSecretKey,
	}

	for key, ptr := range envVars {
		value := os.Getenv(key)
		if value == "" {
			log.Warnf("Missing environment variable: %s", key)
		}
		*ptr = value
	}

	return config, nil
}
