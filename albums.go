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

func (c *Client) GetAlbumTracks(ctx context.Context, id string, opts PageOptions) (*Page[Track], error) {
	target := albumsPath + "/" + url.PathEscape(id) + "/tracks" + opts.encode()
	res, err := c.request(ctx, http.MethodGet, target)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	var page Page[Track]
	if err := json.NewDecoder(res.Body).Decode(&page); err != nil {
		return nil, err
	}

	return &page, nil
}
