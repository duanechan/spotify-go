package spotify

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	s := httptest.NewServer(handler)
	t.Cleanup(s.Close)
	c := NewClient("testaccesstoken", 10*time.Second)
	c.baseURL = s.URL
	return c
}

func TestNewClient(t *testing.T) {
	expected := &Client{
		accessToken: "testaccesstoken",
		baseURL:     "https://api.spotify.com",
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
	actual := NewClient("testaccesstoken", 10*time.Second)

	if !reflect.DeepEqual(expected, actual) {
		t.Errorf("NewClient() = %v, want %v", actual, expected)
	}
}

func TestRequest(t *testing.T) {
	accessToken := "testaccesstoken"
	path := "/v1/albums"
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("Request() = method: %s, want %s", r.Method, http.MethodGet)
		}
		if r.URL.Path != path {
			t.Errorf("Request() = path: %s, want %s", r.URL.Path, path)
		}
		actualToken := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if actualToken != accessToken {
			t.Errorf("Request() = accessToken: %s, want %s", actualToken, accessToken)
		}
	}))

	res, err := c.Request(t.Context(), http.MethodGet, path)
	if err != nil {
		t.Fatalf("Request() = expected err to be nil, got %v", err)
	}
	res.Body.Close()
}
