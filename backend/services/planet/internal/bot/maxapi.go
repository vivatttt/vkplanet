package bot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type MaxAPIClient struct {
	token      string
	baseURL    string
	httpClient *http.Client
}

func NewMaxAPIClient(token string) *MaxAPIClient {
	return &MaxAPIClient{
		token:      token,
		baseURL:    "https://api.max.ru",
		httpClient: &http.Client{},
	}
}

type SendMessageRequest struct {
	ChatID   string   `json:"chat_id"`
	Text     string   `json:"text"`
	Keyboard *Keyboard `json:"keyboard,omitempty"`
}

type Keyboard struct {
	Buttons [][]Button `json:"buttons"`
}

type Button struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data,omitempty"`
	URL          string `json:"url,omitempty"`
}

type BotInfo struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

func (c *MaxAPIClient) SendMessage(req *SendMessageRequest) error {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return err
	}

	httpReq, err := http.NewRequest("POST", c.baseURL+"/bot/v1/messages/send", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	return nil
}

func (c *MaxAPIClient) GetBot() (*BotInfo, error) {
	httpReq, err := http.NewRequest("GET", c.baseURL+"/bot/v1/me", nil)
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	var info BotInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}

	return &info, nil
}

