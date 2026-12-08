package spotify

import (
	"errors"
	"io"
	"net/http"
	"testing"
)

func TestGetAlbum(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		status     int
		body       string
		wantPath   string
		wantName   string
		wantErr    bool
		wantAPIErr *APIError
	}{
		{
			name:     "success",
			id:       "123",
			status:   http.StatusOK,
			body:     `{"id":"123","name":"Nevermind"}`,
			wantPath: "/v1/albums/123",
			wantName: "Nevermind",
		},
		{
			name:     "escaped ID",
			id:       "abc/tracks",
			status:   http.StatusOK,
			body:     `{}`,
			wantPath: "/v1/albums/abc%2Ftracks",
		},
		{
			name:       "not found",
			id:         "124",
			status:     http.StatusNotFound,
			body:       `{"error":{"status":404,"message":"Resource not found"}}`,
			wantPath:   "/v1/albums/124",
			wantErr:    true,
			wantAPIErr: &APIError{Status: http.StatusNotFound, Message: "Resource not found"},
		},
		{
			name:       "empty error object",
			id:         "125",
			status:     http.StatusInternalServerError,
			body:       `{}`,
			wantPath:   "/v1/albums/125",
			wantErr:    true,
			wantAPIErr: &APIError{Status: http.StatusInternalServerError},
		},
		{
			name:     "non-JSON error",
			id:       "126",
			status:   http.StatusBadGateway,
			body:     "Bad Gateway",
			wantPath: "/v1/albums/126",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.EscapedPath(); got != tt.wantPath {
					t.Errorf("path = %s, want %s", got, tt.wantPath)
				}
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			})

			album, err := c.GetAlbum(t.Context(), tt.id)

			if tt.wantErr {
				if err == nil {
					t.Fatal("GetAlbum() error = nil, want error")
				}
				if album != nil {
					t.Errorf("GetAlbum() album = %v, want nil", album)
				}
				if tt.wantAPIErr != nil {
					got, ok := errors.AsType[APIError](err)
					if !ok {
						t.Fatalf("GetAlbum() error = %v, want APIError", err)
					}
					if got != *tt.wantAPIErr {
						t.Errorf("APIError = %+v, want %+v", got, *tt.wantAPIErr)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("GetAlbum() error = %v, want nil", err)
			}
			if album.Name != tt.wantName {
				t.Errorf("name = %q, want %q", album.Name, tt.wantName)
			}
		})
	}
}

func TestGetAlbumTracks(t *testing.T) {
	const okBody = `{"items":[{"name":"Song"}],"total":1}`

	tests := []struct {
		name      string
		id        string
		opts      PageOptions
		status    int
		body      string
		wantPath  string
		wantQuery string
		wantErr   bool
	}{
		{
			name:     "no options",
			id:       "123",
			status:   http.StatusOK,
			body:     okBody,
			wantPath: "/v1/albums/123/tracks",
		},
		{
			name:      "with paging",
			id:        "123",
			opts:      PageOptions{Limit: 10, Offset: 5},
			status:    http.StatusOK,
			body:      okBody,
			wantPath:  "/v1/albums/123/tracks",
			wantQuery: "limit=10&offset=5",
		},
		{
			name:     "escaped ID",
			id:       "a/b",
			status:   http.StatusOK,
			body:     okBody,
			wantPath: "/v1/albums/a%2Fb/tracks",
		},
		{
			name:     "not found",
			id:       "124",
			status:   http.StatusNotFound,
			body:     `{"error":{"status":404,"message":"Resource not found"}}`,
			wantPath: "/v1/albums/124/tracks",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.EscapedPath(); got != tt.wantPath {
					t.Errorf("path = %q, want %q", got, tt.wantPath)
				}
				if got := r.URL.RawQuery; got != tt.wantQuery {
					t.Errorf("query = %q, want %q", got, tt.wantQuery)
				}
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			})

			page, err := c.GetAlbumTracks(t.Context(), tt.id, tt.opts)

			if tt.wantErr {
				if err == nil {
					t.Fatal("GetAlbumTracks() error = nil, want error")
				}
				if page != nil {
					t.Errorf("GetAlbumTracks() page = %v, want nil", page)
				}
				return
			}

			if err != nil {
				t.Fatalf("GetAlbumTracks() error = %v, want nil", err)
			}
			if len(page.Items) != 1 {
				t.Fatalf("len(Items) = %d, want 1", len(page.Items))
			}
			if got := page.Items[0].Name; got != "Song" {
				t.Errorf("Items[0].Name = %q, want %q", got, "Song")
			}
		})
	}
}
