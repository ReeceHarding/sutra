package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/debrajrout/sutra/internal/auth"
	"github.com/debrajrout/sutra/internal/engine"
	"github.com/debrajrout/sutra/internal/store"
	"github.com/debrajrout/sutra/sdk/api"
)

// The database is unreachable: 400 means the request was refused before it, and
// 503 means it was accepted and the outage was reported as before.
func TestInvalidRequestText(t *testing.T) {
	db, err := store.Open(context.Background(), "postgres://sutra@127.0.0.1:1/sutra?sslmode=disable&connect_timeout=1", 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	(&Handler{Auth: &auth.Checker{Off: true}, Engine: &engine.Engine{DB: db},
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))}).Routes(mux)
	const base = "/api/v1/namespaces/default"
	for path, status := range map[string]int{
		base + "/workflows/order%00":                 http.StatusBadRequest,
		base + "/workflows/order%ff":                 http.StatusBadRequest,
		base + "/queues/q%00":                        http.StatusBadRequest,
		base + "/queues/q%ff":                        http.StatusBadRequest,
		base + "/workflows?queue=%00":                http.StatusBadRequest,
		base + "/workflows?queue=%ff":                http.StatusBadRequest,
		base + "/workflows?tag.org=%00":              http.StatusBadRequest,
		base + "/workflows?tag.org=%ff":              http.StatusBadRequest,
		base + "/workflows?tag.%00=acme":             http.StatusBadRequest,
		base + "/workflows?status=a&type=b&type=%00": http.StatusBadRequest,
		"/api/v1/namespaces/a%00/workflows":          http.StatusBadRequest,

		base + "/workflows/my%20order%20%F0%9F%9A%80":         http.StatusServiceUnavailable,
		base + "/queues/%E0%A4%95%E0%A4%A4%E0%A4%BE%E0%A4%B0": http.StatusServiceUnavailable,
		base + "/workflows?queue=%E6%B3%A8%E6%96%87+queue":    http.StatusServiceUnavailable,
		base + "/workflows?tag.r%C3%A9gion=%F0%9F%8C%8D":      http.StatusServiceUnavailable,
		base + "/workflows/" + strings.Repeat("a", 600):       http.StatusServiceUnavailable, // no length limit on reads
	} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		var body api.APIError
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Errorf("%s: body %q: %v", path, w.Body, err)
			continue
		}
		code := map[int]string{http.StatusBadRequest: engine.CodeBadRequest, http.StatusServiceUnavailable: "UNAVAILABLE"}[status]
		if w.Code != status || body.Code != code {
			t.Errorf("%s: %d %s, want %d %s", path, w.Code, body.Code, status, code)
		}
	}
}
