package spotify

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	accessToken string
	baseURL     string
	httpClient  *http.Client
}

func NewClient(accessToken string, timeout time.Duration) *Client {
	return &Client{
		accessToken: accessToken,
		baseURL:     "https://api.spotify.com",
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c Client) Request(ctx context.Context, method, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	if res.StatusCode > 299 || res.StatusCode < http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("unexpected status: %d", res.StatusCode)
	}

	return res, nil
}
