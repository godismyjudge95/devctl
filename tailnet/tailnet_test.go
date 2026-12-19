package tailnet

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeTailscale writes a tailscale that logs its args to log and prints
// status for "status --json".
func fakeTailscale(t *testing.T, status string) (CLI, string) {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "args.log")
	script := "#!/bin/sh\necho \"$*\" >> " + log + "\n" +
		"if [ \"$1\" = status ]; then cat <<'JSON'\n" + status + "\nJSON\nfi\n" +
		"if [ \"$1 $4\" = \"serve fail\" ]; then echo 'serve failed: no permission' >&2; exit 1; fi\n"
	bin := filepath.Join(dir, "tailscale")
	if err := os.WriteFile(bin, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	return CLI{Bin: bin}, log
}

func TestSelf(t *testing.T) {
	cli, _ := fakeTailscale(t, `{"BackendState":"Running","Self":{"DNSName":"dmac.tail1.ts.net."},"CertDomains":["dmac.tail1.ts.net"]}`)
	n, err := cli.Self(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if n != (Node{Name: "dmac.tail1.ts.net", HTTPS: true}) {
		t.Errorf("Self = %+v", n)
	}

	cli, _ = fakeTailscale(t, `{"BackendState":"Running","Self":{"DNSName":"dmac.tail1.ts.net."}}`)
	if n, err := cli.Self(context.Background()); err != nil || n.HTTPS {
		t.Errorf("no cert domains: %+v, %v; want HTTPS false", n, err)
	}

	cli, _ = fakeTailscale(t, `{"BackendState":"NeedsLogin","Self":{"DNSName":""}}`)
	if _, err := cli.Self(context.Background()); err == nil || !strings.Contains(err.Error(), "sign in") {
		t.Errorf("logged out: err = %v", err)
	}
}

func TestServeAndUnserveArgs(t *testing.T) {
	cli, log := fakeTailscale(t, "")
	if err := cli.Serve(context.Background(), 8443, 41234); err != nil {
		t.Fatal(err)
	}
	if err := cli.Unserve(context.Background(), 8443); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(log)
	want := "serve --bg --yes --https=8443 http://127.0.0.1:41234\nserve --yes --https=8443 off\n"
	if string(b) != want {
		t.Errorf("args =\n%s\nwant\n%s", b, want)
	}
}

func TestRunReportsStderr(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "tailscale")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho 'Access denied: serve config denied' >&2\nexit 1\n"), 0755); err != nil {
		t.Fatal(err)
	}
	err := CLI{Bin: bin}.Serve(context.Background(), 443, 1)
	if err == nil || !strings.Contains(err.Error(), "Access denied: serve config denied") {
		t.Errorf("err = %v, want the tailscale message", err)
	}
}

func TestFind(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "tailscale")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}
	cli, err := Find("/nonexistent:" + dir)
	if err != nil || cli.Bin != bin {
		t.Errorf("Find = %+v, %v", cli, err)
	}
}

func TestURL(t *testing.T) {
	if got := URL("a.ts.net", 443); got != "https://a.ts.net" {
		t.Errorf("URL 443 = %q", got)
	}
	if got := URL("a.ts.net", 8443); got != "https://a.ts.net:8443" {
		t.Errorf("URL 8443 = %q", got)
	}
}
