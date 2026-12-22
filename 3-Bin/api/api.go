package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"json-cloud-cli/bins"
	"json-cloud-cli/config"
	"net/http"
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
}

func NewClient(baseURL string, config config.Config) *Client {
	return &Client{
		BaseURL: baseURL,
		Config: config,
	}
}

func (c *Client) CreateBin(data []byte, nameBin string) (*bins.Bin, error) {
	url := fmt.Sprintf("%s/b", c.BaseURL)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Master-Key", c.Config.Key)
	req.Header.Set("X-Access-Key", c.Config.AccessKey)
	req.Header.Set("X-Bin-Name", nameBin)
	client := http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(string(body))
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
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("X-Master-Key", c.Config.Key)
	req.Header.Set("X-Access-Key", c.Config.AccessKey)
	req.Header.Set("X-Bin-Meta", "false")
	client := http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", errors.New(string(data))
	}
	
	return string(data), nil
}

func (c *Client) UpdateBin(id string, data []byte) error {
	url := fmt.Sprintf("%s/b/%s", c.BaseURL, id)
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Master-Key", c.Config.Key)
	req.Header.Set("X-Access-Key", c.Config.AccessKey)
	client := http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return errors.New(string(body))
	}
	return nil
}

func (c *Client) DeleteBin(id string) error {
	url := fmt.Sprintf("%s/b/%s", c.BaseURL, id)
	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Master-Key", c.Config.Key)
	req.Header.Set("X-Access-Key", c.Config.AccessKey)
	client := http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return errors.New(string(body))
	}
	return nil
}