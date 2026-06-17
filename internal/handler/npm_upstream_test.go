package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/git-pkgs/registries/fetch"
)

// TestNPMUsesConfiguredUpstream verifies the npm handler fetches metadata from
// the configured upstream URL rather than the hardcoded public registry.
func TestNPMUsesConfiguredUpstream(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"lodash","versions":{}}`))
	}))
	defer srv.Close()

	h := NewNPMHandler(testProxy(), "http://localhost:8080", srv.URL)

	req := httptest.NewRequest(http.MethodGet, "/lodash", nil)
	rec := httptest.NewRecorder()
	h.handlePackageMetadata(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if gotPath != "/lodash" {
		t.Fatalf("request hit upstream path %q, want /lodash (configured upstream not used)", gotPath)
	}
}

func TestNPMDefaultsToPublicRegistryWhenUpstreamEmpty(t *testing.T) {
	h := NewNPMHandler(testProxy(), "http://localhost:8080", "")
	if h.upstreamURL != npmUpstream {
		t.Errorf("upstreamURL = %q, want %q", h.upstreamURL, npmUpstream)
	}
}

func TestNPMTrimsUpstreamTrailingSlash(t *testing.T) {
	h := NewNPMHandler(testProxy(), "http://localhost:8080", "https://npm.internal.example/")
	if h.upstreamURL != "https://npm.internal.example" {
		t.Errorf("upstreamURL = %q, want https://npm.internal.example", h.upstreamURL)
	}
}

// TestNPMDownloadUsesConfiguredUpstream verifies tarball downloads are fetched
// from the configured upstream (not the registries resolver's default), so npm
// traffic is fully routed through the configured registry.
func TestNPMDownloadUsesConfiguredUpstream(t *testing.T) {
	proxy, _, _, fetcher := setupTestProxy(t)
	fetcher.artifact = &fetch.Artifact{
		Body:        io.NopCloser(strings.NewReader("tarball-bytes")),
		ContentType: "application/octet-stream",
	}

	h := NewNPMHandler(proxy, "http://localhost:8080", "https://npm.internal.example")

	req := httptest.NewRequest(http.MethodGet, "/lodash/-/lodash-4.17.21.tgz", nil)
	rec := httptest.NewRecorder()
	h.handleDownload(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	const want = "https://npm.internal.example/lodash/-/lodash-4.17.21.tgz"
	if fetcher.fetchedURL != want {
		t.Fatalf("download fetched %q, want %q (not routed to configured upstream)", fetcher.fetchedURL, want)
	}
}
