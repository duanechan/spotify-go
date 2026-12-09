package spotify

import (
	"context"
	"net/url"
)

const (
	albumsPath     = "/v1/albums"
	userAlbumsPath = "/v1/me/albums"
)

func (c *Client) GetAlbum(ctx context.Context, id string) (*Album, error) {
	target := albumsPath + "/" + url.PathEscape(id)
	album, err := c.get[Album](ctx, target)
	if err != nil {
		return nil, err
	}

	return album, nil
}

func (c *Client) GetAlbumTracks(ctx context.Context, id string, opts PageOptions) (*Page[Track], error) {
	target := albumsPath + "/" + url.PathEscape(id) + "/tracks" + opts.encode()
	page, err := c.get[Page[Track]](ctx, target)
	if err != nil {
		return nil, err
	}

	return page, nil
}

func (c *Client) GetSavedAlbums(ctx context.Context, opts PageOptions) (*Page[SavedAlbum], error) {
	target := userAlbumsPath + opts.encode()
	page, err := c.get[Page[SavedAlbum]](ctx, target)
	if err != nil {
		return nil, err
	}

	return page, nil
}
