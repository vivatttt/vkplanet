package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"planet/internal/domain"
	"time"
)

type VKStubClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewVKStubClient(baseURL string) *VKStubClient {
	return &VKStubClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *VKStubClient) GetFunds(category, status *string, limit, offset int) (*domain.CharityFundsListResponse, error) {
	url := fmt.Sprintf("%s/api/v1/funds?limit=%d&offset=%d", c.baseURL, limit, offset)
	
	if category != nil && *category != "" {
		url += fmt.Sprintf("&category=%s", *category)
	}
	if status != nil && *status != "" {
		url += fmt.Sprintf("&status=%s", *status)
	}

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get funds: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var result domain.CharityFundsListResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

func (c *VKStubClient) GetFund(fundID string) (*domain.CharityFund, error) {
	url := fmt.Sprintf("%s/api/v1/funds/%s", c.baseURL, fundID)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get fund: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var result domain.CharityFund
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

func (c *VKStubClient) Donate(fundID string, amount int64) (*domain.VKStubDonationResponse, error) {
	reqBody := domain.VKStubDonationRequest{
		FundID: fundID,
		Amount: amount,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/donate", c.baseURL)
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to donate: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var result domain.VKStubDonationResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

func (c *VKStubClient) PurchaseSubscription(serviceType string, durationMonths int) (*domain.VKStubSubscriptionResponse, error) {
	reqBody := domain.VKStubSubscriptionRequest{
		ServiceType:    serviceType,
		DurationMonths: durationMonths,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/purchase/subscription", c.baseURL)
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to purchase subscription: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var result domain.VKStubSubscriptionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}


