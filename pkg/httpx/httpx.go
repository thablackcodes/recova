package httpx

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
	headers    map[string]string
	timeout    time.Duration
}

type Option func(*Client)

func WithHeader(key, value string) Option {
	return func(c *Client) {
		c.headers[key] = value
	}
}

func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		c.timeout = d
	}
}

func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		if client != nil {
			c.httpClient = client
		}
	}
}

func WithInsecureTLS() Option {
	return func(c *Client) {
		c.httpClient.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
	}
}

func New(baseURL string, opts ...Option) *Client {
	c := &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{},
		headers:    make(map[string]string),
	}
	for _, opt := range opts {
		opt(c)
	}

	if c.timeout > 0 {
		c.httpClient.Timeout = c.timeout
	}

	return c
}

type Request struct {
	Context      context.Context
	Method       string
	Path         string
	Body         any
	Headers      map[string]string
	SuccessCodes []int
}

func Do[T any](c *Client, req Request) (*T, error) {
	url := c.baseURL + req.Path

	var reqBody io.Reader
	if req.Body != nil {
		b, err := json.Marshal(req.Body)
		if err != nil {
			return nil, fmt.Errorf("httpclient: marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(b)
	}

	ctx := req.Context
	if ctx == nil {
		ctx = context.Background()
	}
	httpReq, err := http.NewRequestWithContext(ctx, req.Method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("httpclient: create request [%s %s]: %w", req.Method, url, err)
	}

	for k, v := range c.headers {
		httpReq.Header.Set(k, v)
	}
	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}
	if req.Body != nil && httpReq.Header.Get("Content-Type") == "" {
		httpReq.Header.Set("Content-Type", "application/json")
	}

	log.Printf("INFO: [httpclient] %s %s", req.Method, url)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("httpclient: send request [%s %s]: %w", req.Method, url, err)
	}
	defer resp.Body.Close()

	successCodes := req.SuccessCodes
	if len(successCodes) == 0 {
		successCodes = []int{http.StatusOK, http.StatusCreated, http.StatusNoContent, http.StatusAccepted}
	}

	if !isSuccess(resp.StatusCode, successCodes) {
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Printf("ERROR: [httpclient] %s %s failed (status %d): %s", req.Method, url, resp.StatusCode, string(bodyBytes))
		return nil, fmt.Errorf("httpclient: %s %s returned status %d: %s", req.Method, url, resp.StatusCode, string(bodyBytes))
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("httpclient: read response body [%s %s]: %w", req.Method, url, err)
	}

	var result T
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return nil, fmt.Errorf("httpclient: decode response [%s %s]: %w", req.Method, url, err)
	}

	return &result, nil
}

func DoNoResponse(c *Client, req Request) error {
	_, err := Do[struct{}](c, req)
	if err != nil && (err.Error() == "EOF" || containsEOF(err.Error())) {
		return nil
	}
	return err
}

func isSuccess(code int, allowed []int) bool {
	for _, c := range allowed {
		if code == c {
			return true
		}
	}
	return false
}

func containsEOF(s string) bool {
	for i := 0; i <= len(s)-3; i++ {
		if s[i] == 'E' && s[i+1] == 'O' && s[i+2] == 'F' {
			return true
		}
	}
	return false
}
