package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"json-cloud-cli/bins"
	"json-cloud-cli/config"
	"net/http"
	"time"
)

const DefaultBaseURL = "https://api.jsonbin.io/v3"

type ApiClient interface {
	CreateBin(data []byte, nameBin string) (*bins.Bin, error)
	GetBin(id string) (string, error)
	UpdateBin(id string, data []byte) error
	DeleteBin(id string) error
}

type createResponse struct {
	Metadata bins.Bin `json:"metadata"`
}

type Client struct {
	BaseURL string
	Config config.Config
	httpClient *http.Client
}

func NewClient(baseURL string, config config.Config) *Client {
	return &Client{
		BaseURL: baseURL,
		Config: config,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) doRequest(method, url string, data []byte, headers map[string]string) ([]byte, error) {
	var bodyReader io.Reader
	if data != nil {
		bodyReader = bytes.NewBuffer(data)
	}
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Master-Key", c.Config.Key)
	req.Header.Set("X-Access-Key", c.Config.AccessKey)
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

func (c *Client) CreateBin(data []byte, nameBin string) (*bins.Bin, error) {
	url := fmt.Sprintf("%s/b", c.BaseURL)
	headers := map[string]string{
		"Content-Type": "application/json",
		"X-Bin-Name": nameBin,
	}
	body, err := c.doRequest(http.MethodPost, url, data, headers)
	if err != nil {
		return nil, err
	}
	var metadata createResponse
	err = json.Unmarshal(body, &metadata)
	if err != nil {
		return nil, err
	}
	return &metadata.Metadata, nil
}

func (c *Client) GetBin(id string) (string, error) {
	url := fmt.Sprintf("%s/b/%s", c.BaseURL, id)
	headers := map[string]string{
		"X-Bin-Meta": "false",
	}
	body, err := c.doRequest(http.MethodGet, url, nil, headers)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (c *Client) UpdateBin(id string, data []byte) error {
	url := fmt.Sprintf("%s/b/%s", c.BaseURL, id)
	headers := map[string]string{
		"Content-Type": "application/json",
	}
	_, err := c.doRequest(http.MethodPut, url, data, headers)
	return err
}

func (c *Client) DeleteBin(id string) error {
	url := fmt.Sprintf("%s/b/%s", c.BaseURL, id)
	headers := map[string]string{
		"Content-Type": "application/json",
	}
	_, err := c.doRequest(http.MethodDelete, url, nil, headers)
	return err
}
