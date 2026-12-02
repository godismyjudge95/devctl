package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgormly/devctl/php"
)

// fakePHPReleases serves one php-binaries release whose manifest lists 8.5 at
// patch. With down set, every request fails.
func fakePHPReleases(t *testing.T, tag, patch string, down *bool) {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if *down {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		switch r.URL.Path {
		case "/releases":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"tag_name": tag}})
		case "/download/" + tag + "/php-binaries.json":
			_ = json.NewEncoder(w).Encode(php.ReleaseManifest{
				ReleaseTag:  tag,
				PHPVersions: map[string]string{"8.5": patch},
				Assets:      map[string]php.ReleaseAssets{"8.5": {CLI: "php-8.5-cli-linux-x86_64", FPM: "php-8.5-fpm-linux-x86_64"}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(ts.Close)
	t.Setenv("DEVCTL_PHP_RELEASES_API_BASE", ts.URL)
	t.Setenv("DEVCTL_PHP_RELEASES_DOWNLOAD_BASE", ts.URL+"/download")
}

func TestLatestPHPManifestForUpdate_SeesReleasePublishedAfterCache(t *testing.T) {
	down := false
	fakePHPReleases(t, "php-binaries-20261202.1", "8.5.13", &down)
	s := &Server{}
	s.SetPHPLatestManifest(&php.ReleaseManifest{
		ReleaseTag:  "php-binaries-20261109.1",
		PHPVersions: map[string]string{"8.5": "8.5.8"},
	})

	got := s.latestPHPManifestForUpdate(context.Background())

	if got == nil || got.PHPVersions["8.5"] != "8.5.13" {
		t.Fatalf("update manifest = %+v, want 8.5 at 8.5.13", got)
	}
	if cached := s.GetPHPLatestManifest(); cached.ReleaseTag != "php-binaries-20261202.1" {
		t.Fatalf("cached release = %q, want php-binaries-20261202.1", cached.ReleaseTag)
	}
}

func TestLatestPHPManifestForUpdate_UsesCacheWhenGitHubFails(t *testing.T) {
	down := true
	fakePHPReleases(t, "php-binaries-20261202.1", "8.5.13", &down)
	s := &Server{}
	s.SetPHPLatestManifest(&php.ReleaseManifest{
		ReleaseTag:  "php-binaries-20261109.1",
		PHPVersions: map[string]string{"8.5": "8.5.8"},
	})

	got := s.latestPHPManifestForUpdate(context.Background())

	if got == nil || got.PHPVersions["8.5"] != "8.5.8" {
		t.Fatalf("update manifest = %+v, want the cached 8.5.8", got)
	}
}
