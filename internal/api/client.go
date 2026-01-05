package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	BaseURL   = "https://app.cineplexx.at"
	ClientKey = "308330b1-52a5-4883-aee3-304240c22ea1"
	Platform  = "WEB"
)

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) doRequest(method, endpoint string, result interface{}) error {
	url := BaseURL + endpoint

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("client-key", ClientKey)
	req.Header.Set("cineplexx-platform", Platform)
	req.Header.Set("content-type", "application/json;charset=UTF-8")
	req.Header.Set("accept-language", "de")
	req.Header.Set("accept", "*/*")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response: %w", err)
	}

	if err := json.Unmarshal(body, result); err != nil {
		return fmt.Errorf("parsing response: %w", err)
	}

	return nil
}

func (c *Client) Get(endpoint string, result interface{}) error {
	return c.doRequest("GET", endpoint, result)
}
