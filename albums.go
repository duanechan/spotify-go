package spotify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

const albumsPath = "/v1/albums"

func (c *Client) GetAlbum(ctx context.Context, id string) (*Album, error) {
	target := albumsPath + "/" + url.PathEscape(id)
	res, err := c.request(ctx, http.MethodGet, target)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	var album Album
	if err := json.NewDecoder(res.Body).Decode(&album); err != nil {
		return nil, err
	}

	return &album, nil
}
