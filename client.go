package spotify

import (
	"context"
	"encoding/json"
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

func (c Client) request(ctx context.Context, method, path string) (*http.Response, error) {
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
