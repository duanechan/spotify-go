package spotify

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestGetAlbum(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		albumID := "123"
		albumName := "Nevermind"
		path := "/v1/albums/" + albumID
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != path {
				t.Errorf("GetAlbum() = path: %s, want %s", r.URL.Path, path)
			}
			fmt.Fprint(w, `{"id":"`+albumID+`","name":"`+albumName+`"}`)
		})

		album, err := c.GetAlbum(t.Context(), albumID)
		if err != nil {
			t.Fatalf("GetAlbum() = expected err to be nil, got %v", err)
		}

		if album.ID != albumID {
			t.Errorf("GetAlbum() = id: %s, want %s", album.ID, albumID)
		}
		if album.Name != albumName {
			t.Errorf("GetAlbum() = name: %s, want %s", album.Name, albumName)
		}
	})

	t.Run("not found", func(t *testing.T) {
		albumID := "124"
		path := "/v1/albums/" + albumID
		wantErr := APIError{Status: http.StatusNotFound, Message: "Resource not found"}
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != path {
				t.Errorf("GetAlbum() = path: %s, want %s", r.URL.Path, path)
			}

			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":{"status":404,"message":"Resource not found"}}`))
		})

		album, err := c.GetAlbum(t.Context(), albumID)
		if err == nil {
			t.Fatal("GetAlbum() = expected err to be non-nil")
		}
		if album != nil {
			t.Fatalf("GetAlbum() = expected album to be nil, got %v", album)
		}

		gotErr, ok := errors.AsType[APIError](err)
		if !ok {
			t.Fatalf("GetAlbum() = err: %v, want %v", gotErr, wantErr)
		}
		if gotErr != wantErr {
			t.Errorf("GetAlbum() = err: %v, want %v", gotErr, wantErr)
		}
	})
}
