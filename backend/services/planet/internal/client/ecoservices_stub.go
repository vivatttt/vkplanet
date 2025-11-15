package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"planet/internal/domain"
	"time"
)

type EcoServicesClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewEcoServicesClient(baseURL string) *EcoServicesClient {
	return &EcoServicesClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *EcoServicesClient) GetFandomats() (*domain.FandomatsListResponse, error) {
	url := fmt.Sprintf("%s/api/v1/fandomats", c.baseURL)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get fandomats: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var result domain.FandomatsListResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

