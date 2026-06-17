package handler

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestFetchOrCacheMetadataAppliesUpstreamAuth verifies that the configured
// upstream auth header is attached to metadata requests (which go through
// HTTPClient, not the Fetcher). Regression test for auth being applied only to
// artifact downloads.
func TestFetchOrCacheMetadataAppliesUpstreamAuth(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	p := &Proxy{
		Logger:     slog.Default(),
		HTTPClient: http.DefaultClient,
		AuthFunc: func(string) (string, string) {
			return "Authorization", "Bearer test-token"
		},
	}

	if _, _, err := p.FetchOrCacheMetadata(context.Background(), "npm", "lodash", srv.URL+"/lodash", "application/json"); err != nil {
		t.Fatalf("FetchOrCacheMetadata: %v", err)
	}
	if gotAuth != "Bearer test-token" {
		t.Fatalf("upstream Authorization = %q, want %q", gotAuth, "Bearer test-token")
	}
}

// TestApplyUpstreamAuthNoFuncIsNoop verifies no header is set when no AuthFunc
// is configured (default/back-compat behavior).
func TestApplyUpstreamAuthNoFuncIsNoop(t *testing.T) {
	p := &Proxy{Logger: slog.Default()}
	req := httptest.NewRequest(http.MethodGet, "https://example.com/x", nil)
	p.applyUpstreamAuth(req)
	if got := req.Header.Get("Authorization"); got != "" {
		t.Fatalf("Authorization = %q, want empty", got)
	}
}
