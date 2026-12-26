package sutra

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewClientURL(t *testing.T) {
	for _, tc := range []struct {
		url string
		ok  bool
	}{
		{"localhost:7233", false},
		{"127.0.0.1:7233", false},
		{"sutra.internal", false},
		{"ftp://host", false},
		{"http://", false},
		{"http://:7233", false},
		{"http://localhost:7233", true},
		{"http://localhost:7233/", true},
		{"https://host/base", true},
	} {
		_, err := NewClient(ClientOptions{URL: tc.url})
		if tc.ok && err != nil {
			t.Errorf("NewClient(%q): %v", tc.url, err)
		}
		if !tc.ok && (err == nil || !strings.Contains(err.Error(), "http://localhost:7233")) {
			t.Errorf("NewClient(%q) error = %v, want one with an example URL", tc.url, err)
		}
	}
}

func TestNewClientURLError(t *testing.T) {
	_, err := NewClient(ClientOptions{URL: "user:secret@localhost:7233"})
	if err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatalf("error = %v, want one without the password", err)
	}
}

func TestNewClientURLRequestPath(t *testing.T) {
	for _, base := range []string{"", "/", "/base", "/base/"} {
		var got string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if got == "" {
				got = r.URL.Path
			}
			_, _ = w.Write([]byte("{}"))
		}))
		c, err := NewClient(ClientOptions{URL: srv.URL + base})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Describe(context.Background(), "order-1", ""); err != nil {
			t.Fatal(err)
		}
		srv.Close()
		if want := strings.TrimSuffix(base, "/") + "/api/v1/namespaces/default/workflows/order-1"; got != want {
			t.Errorf("base %q: first request path = %q, want %q", base, got, want)
		}
	}
}
