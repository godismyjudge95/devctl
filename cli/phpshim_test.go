package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// bin/php calls the devctl binary with "php-shim". In tests the test binary
// plays devctl.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "php-shim" {
		if err := RunPHPShim(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

func sameDir(a, b string) bool {
	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && ra == rb
}

// phpCLIHandler answers GET /api/php/cli with bin for the directory want.
func phpCLIHandler(want, bin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/php/cli" || !sameDir(r.URL.Query().Get("dir"), want) {
			http.Error(w, "unexpected request "+r.URL.String(), http.StatusBadRequest)
			return
		}
		json.NewEncoder(w).Encode(PHPCLI{Version: "8.3", Site: "app.test", Bin: bin})
	})
}

func TestRunPHPShim_ExecsTheWrapperTheDaemonNames(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "php8.3")
	script := "#!/bin/sh\necho \"$PHP_SHIM_PROBE $*\"\ncat\nexit 3\n"
	if err := os.WriteFile(bin, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	srv := httptest.NewServer(phpCLIHandler(dir, bin))
	defer srv.Close()

	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(self, "php-shim", "artisan", "migrate --force")
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "DEVCTL_ADDR="+strings.TrimPrefix(srv.URL, "http://"), "PHP_SHIM_PROBE=env")
	cmd.Stdin = strings.NewReader("stdin\n")
	out, err := cmd.Output()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 3 {
		t.Fatalf("php-shim exit = %v (stderr %q); want exit code 3", err, stderrOf(err))
	}
	if want := "env artisan migrate --force\nstdin\n"; string(out) != want {
		t.Fatalf("php-shim output = %q; want %q", out, want)
	}
}

func stderrOf(err error) string {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return string(exitErr.Stderr)
	}
	return ""
}

func TestWaitForPHPCLI_ReturnsTheDaemonError(t *testing.T) {
	msg := "PHP 8.4 for app.test is not installed. Install it in the devctl dashboard or change the site's PHP version."
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{"error": msg})
	}))
	defer srv.Close()

	var stderr bytes.Buffer
	start := time.Now()
	_, err := waitForPHPCLI(NewClient(strings.TrimPrefix(srv.URL, "http://")), "/app", 5*time.Second, &stderr)
	if err == nil || err.Error() != msg {
		t.Fatalf("err = %v; want %q", err, msg)
	}
	if time.Since(start) > time.Second || stderr.Len() != 0 {
		t.Fatalf("daemon error retried (took %s, stderr %q); want it at once", time.Since(start), stderr.String())
	}
}

// freeAddr returns a loopback address with nothing listening on it.
func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	return addr
}

func TestWaitForPHPCLI_GivesUpWhenTheDaemonIsDown(t *testing.T) {
	var stderr bytes.Buffer
	_, err := waitForPHPCLI(NewClient(freeAddr(t)), "/app", 300*time.Millisecond, &stderr)
	if err == nil || !strings.Contains(err.Error(), "the daemon is not running") {
		t.Fatalf("err = %v; want the not-running error", err)
	}
	if got := strings.Count(stderr.String(), "\n"); got != 1 || !strings.Contains(stderr.String(), "waiting for the devctl daemon") {
		t.Fatalf("stderr = %q; want one waiting line", stderr.String())
	}
}

func TestWaitForPHPCLI_WaitsForTheDaemonToStart(t *testing.T) {
	addr := freeAddr(t)
	dir := t.TempDir()
	started := make(chan *httptest.Server, 1)
	go func() {
		time.Sleep(200 * time.Millisecond)
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			started <- nil
			return
		}
		srv := httptest.NewUnstartedServer(phpCLIHandler(dir, "/bin/php8.3"))
		srv.Listener.Close()
		srv.Listener = ln
		srv.Start()
		started <- srv
	}()

	var stderr bytes.Buffer
	got, err := waitForPHPCLI(NewClient(addr), dir, 5*time.Second, &stderr)
	if srv := <-started; srv != nil {
		srv.Close()
	}
	if err != nil || got.Bin != "/bin/php8.3" {
		t.Fatalf("waitForPHPCLI = %+v, %v; want the daemon's answer", got, err)
	}
	if got := strings.Count(stderr.String(), "\n"); got != 1 {
		t.Fatalf("stderr = %q; want one waiting line", stderr.String())
	}
}
