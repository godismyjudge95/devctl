package selfupdate

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
)

func TestReleaseAssetName(t *testing.T) {
	cases := []struct {
		goos, want string
	}{
		{"linux", "devctl-linux-x86_64"},
		{"darwin", "devctl-macos-aarch64"},
	}
	for _, tc := range cases {
		got := releaseAssetName(tc.goos)
		if got != tc.want {
			t.Errorf("releaseAssetName(%q) = %q, want %q", tc.goos, got, tc.want)
		}
	}
}

func TestInstallableVersion(t *testing.T) {
	asset := releaseAssetName(runtime.GOOS)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v0.20.0/" + asset:
			w.WriteHeader(http.StatusOK)
		case "/v0.21.0/" + asset:
			http.NotFound(w, r)
		default:
			w.WriteHeader(http.StatusBadGateway)
		}
	}))
	defer ts.Close()
	old := GithubDownloadBase
	GithubDownloadBase = ts.URL
	defer func() { GithubDownloadBase = old }()

	if got, err := installableVersion(context.Background(), "v0.20.0"); err != nil || got != "v0.20.0" {
		t.Errorf("release with binary: got %q, %v; want v0.20.0", got, err)
	}
	if _, err := installableVersion(context.Background(), "v0.21.0"); !errors.Is(err, ErrBinaryNotPublished) {
		t.Errorf("release without binary: err = %v, want ErrBinaryNotPublished", err)
	}
	if _, err := installableVersion(context.Background(), "v0.22.0"); err == nil || errors.Is(err, ErrBinaryNotPublished) {
		t.Errorf("server error: err = %v, want a check error", err)
	}
}
