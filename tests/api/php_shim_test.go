//go:build integration

package apitest

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const phpVersionScript = `echo PHP_MAJOR_VERSION.".".PHP_MINOR_VERSION;`

// phpVersionsByCLI splits the installed PHP versions, newest first, into
// those with a CLI binary and those with only php-fpm.
func phpVersionsByCLI(t *testing.T) (withCLI, withoutCLI []string) {
	t.Helper()
	versions := decodeJSON[[]struct {
		Version string `json:"version"`
	}](t, httpGet(t, "/api/php/versions"))
	for _, v := range versions {
		if _, err := os.Stat(filepath.Join(doctorServerRoot(), "php", v.Version, "php")); err == nil {
			withCLI = append(withCLI, v.Version)
		} else {
			withoutCLI = append(withoutCLI, v.Version)
		}
	}
	return withCLI, withoutCLI
}

func newestCLIPHP(t *testing.T) string {
	t.Helper()
	withCLI, _ := phpVersionsByCLI(t)
	if len(withCLI) == 0 {
		t.Skip("no PHP version with a CLI installed")
	}
	return withCLI[0]
}

func createPHPSite(t *testing.T, domain, phpVersion string) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "devctl-php-shim-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	for _, s := range decodeJSON[[]Site](t, httpGet(t, "/api/sites")) {
		if s.Domain == domain {
			httpDelete(t, "/api/sites/"+s.ID)
		}
	}
	body, status := httpPost(t, "/api/sites", map[string]any{
		"domain":      domain,
		"root_path":   dir,
		"php_version": phpVersion,
	})
	if status != http.StatusCreated {
		t.Fatalf("create site: status %d: %s", status, body)
	}
	site := decodeJSON[Site](t, body)
	t.Cleanup(func() { httpDelete(t, "/api/sites/"+site.ID) })
	return dir
}

type phpCLI struct {
	Version string `json:"version"`
	Site    string `json:"site"`
	Bin     string `json:"bin"`
}

func getPHPCLI(t *testing.T, dir string) phpCLI {
	t.Helper()
	return decodeJSON[phpCLI](t, httpGet(t, "/api/php/cli?dir="+url.QueryEscape(dir)))
}

func phpCLIBin(ver string) string {
	return filepath.Join(doctorServerRoot(), "bin", "php"+ver)
}

// setDefaultPHPVersion sets default_php_version and restores it after the test.
func setDefaultPHPVersion(t *testing.T, ver string) {
	t.Helper()
	old := decodeJSON[map[string]string](t, httpGet(t, "/api/settings"))["default_php_version"]
	if body, status := httpPut(t, "/api/settings", map[string]string{"default_php_version": ver}); status != http.StatusOK {
		t.Fatalf("set default_php_version: status %d: %s", status, body)
	}
	t.Cleanup(func() {
		httpPut(t, "/api/settings", map[string]string{"default_php_version": old})
	})
}

func TestPHPDefaultVersionSetting_RejectsANonVersion(t *testing.T) {
	setDefaultPHPVersion(t, "")
	body, status := httpPut(t, "/api/settings", map[string]string{"default_php_version": "8,4"})
	if status != http.StatusBadRequest {
		t.Fatalf("PUT default_php_version=8,4: status %d: %s; want 400", status, body)
	}
}

func phpShim(dir string, args ...string) *exec.Cmd {
	cmd := exec.Command(filepath.Join(doctorServerRoot(), "bin", "php"), args...)
	cmd.Dir = dir
	return cmd
}

func TestPHPShim_RunsTheSitePHPVersion(t *testing.T) {
	ver := newestCLIPHP(t)
	dir := createPHPSite(t, "php-shim-go.test", ver)
	sub := filepath.Join(dir, "public")
	if err := os.Mkdir(sub, 0755); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{dir, sub} {
		out, err := phpShim(d, "-r", phpVersionScript).Output()
		if err != nil || strings.TrimSpace(string(out)) != ver {
			t.Errorf("bin/php in %s = %q, %v; want %s", d, out, err, ver)
		}
	}
}

func TestPHPShim_SiteVersionWithoutCLIFails(t *testing.T) {
	_, withoutCLI := phpVersionsByCLI(t)
	if len(withoutCLI) == 0 {
		t.Skip("no PHP version without a CLI installed")
	}
	ver := withoutCLI[0]
	dir := createPHPSite(t, "php-shim-nocli-go.test", ver)
	out, err := phpShim(dir, "-r", phpVersionScript).CombinedOutput()
	if err == nil || !strings.Contains(string(out), ver) {
		t.Fatalf("bin/php in a PHP %s site = %q, %v; want a failure that names %s", ver, out, err, ver)
	}
}

func TestPHPShim_OutsideSitesRunsNewestCLI(t *testing.T) {
	ver := newestCLIPHP(t)
	setDefaultPHPVersion(t, "")
	out, err := phpShim(t.TempDir(), "-r", phpVersionScript).Output()
	if err != nil || strings.TrimSpace(string(out)) != ver {
		t.Fatalf("bin/php outside any site = %q, %v; want %s", out, err, ver)
	}
}

func TestPHPShim_PassesArgsStdinEnvAndExitCode(t *testing.T) {
	ver := newestCLIPHP(t)
	dir := createPHPSite(t, "php-shim-io-go.test", ver)
	cmd := phpShim(dir, "-r", `echo getenv("PHP_SHIM_PROBE"), stream_get_contents(STDIN); exit(3);`)
	cmd.Env = append(os.Environ(), "PHP_SHIM_PROBE=env-")
	cmd.Stdin = strings.NewReader("stdin")
	out, err := cmd.Output()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 3 {
		t.Fatalf("bin/php exit = %v; want exit code 3", err)
	}
	if string(out) != "env-stdin" {
		t.Fatalf("bin/php output = %q; want %q", out, "env-stdin")
	}
}

func TestPHPCLI_SiteAndSubdirectory(t *testing.T) {
	ver := newestCLIPHP(t)
	dir := createPHPSite(t, "php-cli-api.test", ver)
	sub := filepath.Join(dir, "public")
	if err := os.Mkdir(sub, 0755); err != nil {
		t.Fatal(err)
	}
	want := phpCLI{Version: ver, Site: "php-cli-api.test", Bin: phpCLIBin(ver)}
	for _, d := range []string{dir, sub} {
		if got := getPHPCLI(t, d); got != want {
			t.Errorf("GET /api/php/cli in %s = %+v; want %+v", d, got, want)
		}
	}
}

func TestPHPCLI_SiteVersionNotInstalledIsAConflict(t *testing.T) {
	dir := createPHPSite(t, "php-cli-missing.test", "5.6")
	body := httpGetStatus(t, "/api/php/cli?dir="+url.QueryEscape(dir), http.StatusConflict)
	msg := decodeJSON[map[string]string](t, body)["error"]
	if !strings.Contains(msg, "PHP 5.6 for php-cli-missing.test is not installed") {
		t.Fatalf("error = %q; want the not-installed message", msg)
	}
}

func TestPHPCLI_RejectsARelativeDir(t *testing.T) {
	httpGetStatus(t, "/api/php/cli?dir=relative/path", http.StatusBadRequest)
	httpGetStatus(t, "/api/php/cli", http.StatusBadRequest)
}

func TestPHPCLI_OutsideSitesUsesTheDefault(t *testing.T) {
	withCLI, _ := phpVersionsByCLI(t)
	if len(withCLI) == 0 {
		t.Skip("no PHP version with a CLI installed")
	}
	outside := t.TempDir()

	setDefaultPHPVersion(t, "")
	if got := getPHPCLI(t, outside); got != (phpCLI{Version: withCLI[0], Bin: phpCLIBin(withCLI[0])}) {
		t.Errorf("empty setting: GET /api/php/cli = %+v; want the newest CLI %s", got, withCLI[0])
	}

	setDefaultPHPVersion(t, "5.6")
	if got := getPHPCLI(t, outside); got.Version != withCLI[0] {
		t.Errorf("setting without a CLI: version = %q; want the newest CLI %s", got.Version, withCLI[0])
	}

	// The oldest CLI version differs from the newest when two are installed,
	// so this case shows the setting is read rather than the newest fallback.
	oldest := withCLI[len(withCLI)-1]
	setDefaultPHPVersion(t, oldest)
	if got := getPHPCLI(t, outside); got.Version != oldest {
		t.Errorf("setting %s: version = %q; want %s", oldest, got.Version, oldest)
	}
	out, err := phpShim(outside, "-r", phpVersionScript).Output()
	if err != nil || strings.TrimSpace(string(out)) != oldest {
		t.Errorf("bin/php outside any site with setting %s = %q, %v", oldest, out, err)
	}
}
