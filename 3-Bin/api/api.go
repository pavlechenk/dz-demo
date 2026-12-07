package api

import (
	"fmt"
	"json-cloud-cli/config"
)

type Client struct {
	BaseURL string
	Config config.Config
}

func NewClient(baseURL string, config config.Config) *Client {
	return &Client{
		BaseURL: baseURL,
		Config: config,
	}
}

func (c *Client) FetchData() (string, error) {
	fmt.Printf("[MOCK API] Запрос отправлен на %s\n", c.BaseURL)
	return `{"status": "ok", "data": "mock response"}`, nil
}
