package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxRetries = 3

type GreenClient struct {
	httpClient  *http.Client
	defaultHost string
}

func NewClient() *GreenClient {
	return &GreenClient{
		httpClient:  &http.Client{Timeout: 30 * time.Second},
		defaultHost: "api.greenapi.com",
	}
}

func (c *GreenClient) Execute(ctx context.Context, id, token, method string, payload interface{}) (json.RawMessage, error) {
	if id == "" || token == "" {
		return nil, fmt.Errorf("idInstance and apiTokenInstance are required")
	}

	host := c.defaultHost
	if len(id) >= 4 {
		host = fmt.Sprintf("%s.%s", id[:4], c.defaultHost)
	}

	url := fmt.Sprintf("https://%s/waInstance%s/%s/%s", host, id, method, token)

	var lastErr error
	for i := 0; i < maxRetries; i++ {
		res, retry, err := c.call(ctx, url, payload)
		if err == nil {
			return res, nil
		}
		lastErr = err
		if !retry {
			break
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return nil, fmt.Errorf("failed after %d attempts: %w", maxRetries, lastErr)
}

func (c *GreenClient) call(ctx context.Context, url string, payload interface{}) (json.RawMessage, bool, error) {
	req, err := c.buildRequest(ctx, url, payload)
	if err != nil {
		return nil, false, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 && resp.StatusCode < 500 {
		body, _ := io.ReadAll(resp.Body)
		return nil, false, fmt.Errorf("client error: %d, body: %s", resp.StatusCode, string(body))
	}

	if resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("server error: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, false, err
	}

	return body, false, nil
}

func (c *GreenClient) buildRequest(ctx context.Context, url string, payload interface{}) (*http.Request, error) {
	httpMethod := http.MethodGet
	var body io.Reader

	if payload != nil {
		httpMethod = http.MethodPost
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		body = bytes.NewBuffer(b)
	}

	req, err := http.NewRequestWithContext(ctx, httpMethod, url, body)
	if err != nil {
		return nil, err
	}

	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}
