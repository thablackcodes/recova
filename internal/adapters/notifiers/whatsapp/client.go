package whatsapp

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

var ErrUnsupported = errors.New("whatsapp: unsupported operation")

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

func NewClient(baseURL, token string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), token: token, http: httpClient}
}

func (c *Client) SendWhatsApp(ctx context.Context, phone, template string, params map[string]string) error {
	if c.token == "" {
		return errors.New("whatsapp: token not configured")
	}
	parameters := make([]map[string]string, 0, len(params))
	for _, v := range orderedValues(params) {
		parameters = append(parameters, map[string]string{"type": "text", "text": v})
	}

	body, _ := json.Marshal(map[string]any{
		"messaging_product": "whatsapp",
		"to":                phone,
		"type":              "template",
		"template": map[string]any{
			"name": template,
			"language": map[string]string{
				"code": "en",
			},
			"components": []map[string]any{
				{"type": "body", "parameters": parameters},
			},
		},
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/messages", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("whatsapp: send: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
		return fmt.Errorf("whatsapp: send status %d: %s", resp.StatusCode, string(raw))
	}
	return nil
}

func (c *Client) SendSMS(ctx context.Context, phone, message string) error {
	return ErrUnsupported
}

func orderedValues(params map[string]string) []string {
	keys := []string{"reference", "amount", "link"}
	out := make([]string, 0, len(params))
	seen := map[string]bool{}
	for _, k := range keys {
		if v, ok := params[k]; ok {
			out = append(out, v)
			seen[k] = true
		}
	}
	for k, v := range params {
		if !seen[k] {
			out = append(out, v)
		}
	}
	return out
}
