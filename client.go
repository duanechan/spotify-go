package spotify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	accessToken TokenSource
	baseURL     string
	httpClient  *http.Client
}

func NewClient(accessToken string, timeout time.Duration) *Client {
	return NewClientWithTokenSource(StaticToken(accessToken), timeout)
}

func NewClientWithTokenSource(src TokenSource, timeout time.Duration) *Client {
	return &Client{
		accessToken: src,
		baseURL:     "https://api.spotify.com",
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) request(ctx context.Context, method, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}

	accessToken, err := c.accessToken.Token(ctx)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	if res.StatusCode > 299 || res.StatusCode < http.StatusOK {
		defer res.Body.Close()

		var errRes errorResponse
		if err := json.NewDecoder(res.Body).Decode(&errRes); err != nil {
			return nil, fmt.Errorf("failed to decode error response: %d", res.StatusCode)
		}

		if errRes.Error.Status == 0 {
			errRes.Error.Status = res.StatusCode
		}

		return nil, errRes.Error
	}

	return res, nil
}

func (c *Client) get[T any](ctx context.Context, path string) (*T, error) {
	res, err := c.request(ctx, http.MethodGet, path)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	var resource T
	if err := json.NewDecoder(res.Body).Decode(&resource); err != nil {
		return nil, err
	}

	return &resource, nil
}
