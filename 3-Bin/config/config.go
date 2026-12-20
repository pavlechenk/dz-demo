package config

import "os"

type Config struct {
	Key string
	AccessKey string
}

func NewConfig(keyEnv, accessKeyEnv string) *Config {
	key := os.Getenv(keyEnv)
	if key == "" {
		panic("Отсутствует " + keyEnv + " в окружении")
	}

	accessKey := os.Getenv(accessKeyEnv)
	if accessKey == "" {
		panic("Отсутствует " + accessKeyEnv + " в окружении")
	}

	return &Config{
		Key:       key,
		AccessKey: accessKey,
	}
}