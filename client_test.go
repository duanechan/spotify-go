package spotify

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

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
	timeout := 10 * time.Second
	path := "/v1/albums"

	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	defer s.Close()

	c := NewClient(accessToken, timeout)
	c.baseURL = s.URL

	res, err := c.Request(t.Context(), http.MethodGet, path)
	if err != nil {
		t.Fatalf("Request() = expected err to be nil, got %v", err)
	}
	res.Body.Close()
}
