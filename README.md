# Spotify Web Client in Go

A client library for Spotify's Web API, written in Go with only the standard library. It provides typed responses, context support and inspectable API errors.

This project is a work in progress. It currently supports fetching albums and album tracks, and you need to supply your own access token.

## Installation

```bash
go get github.com/duanechan/spotify-go
```

## Requirements

- **Go 1.27+**
- **Spotify Premium for Development Mode**

## Prerequisites

- **Access Token** – to generate one, you must create an app on Spotify's [developer dashboard](https://developer.spotify.com/dashboard). Copy your client ID and secret, then run:

### Linux:

```bash
curl -X POST https://accounts.spotify.com/api/token \
    -u "$SPOTIFY_ID:$SPOTIFY_SECRET" \
    -d grant_type=client_credentials
```

### Windows

```powershell
curl.exe -X POST https://accounts.spotify.com/api/token -u "${env:SPOTIFY_ID}:${env:SPOTIFY_SECRET}" -d grant_type=client_credentials
```

**Note:** _Tokens expire after 1 hour_

## Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/duanechan/spotify-go"
)

func main() {
	accessToken := os.Getenv("SPOTIFY_TOKEN")
	if accessToken == "" {
		fmt.Println("error: access token not set")
		os.Exit(1)
	}

	client := spotify.NewClient(accessToken, 10 * time.Second)

	album, err := client.GetAlbum(context.Background(), "4aawyAB9vmqN3uQ7FjRGTy")
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	fmt.Println(album.Name)
}
```

## Supported Methods (WIP)

| Method           | Description                                                                          | Returns               |
| ---------------- | ------------------------------------------------------------------------------------ | --------------------- |
| `GetAlbum`       | Fetches a single album by ID, including its artists, images and first page of tracks | `*Album, error`       |
| `GetAlbumTracks` | Fetches a page of an album's tracks. Zero `Limit` or `Offset` uses Spotify's default | `*Page[Track], error` |
