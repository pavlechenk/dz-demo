package config

import "os"

type Config struct {
	Key string
}

func NewConfig(key string) *Config {
	value := os.Getenv(key)
	if value == "" {
		panic("Отсутсвует KEY в окружении")
	}
	return &Config{Key: value}
}