package termii

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var ErrUnsupported = errors.New("termii: unsupported operation")

type Client struct {
	baseURL string
	apiKey  string
	sender  string
	http    *http.Client
}

func NewClient(baseURL, apiKey, sender string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, sender: sender, http: httpClient}
}

func (c *Client) SendSMS(ctx context.Context, phone, message string) error {
	if c.apiKey == "" {
		return errors.New("termii: api key not configured")
	}
	body, _ := json.Marshal(map[string]any{
		"to":      phone,
		"from":    c.sender,
		"sms":     message,
		"type":    "plain",
		"channel": "generic",
		"api_key": c.apiKey,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/sms/send", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("termii: send sms: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
		return fmt.Errorf("termii: send sms status %d: %s", resp.StatusCode, string(raw))
	}
	return nil
}

func (c *Client) SendWhatsApp(ctx context.Context, phone, template string, params map[string]string) error {
	return ErrUnsupported
}
