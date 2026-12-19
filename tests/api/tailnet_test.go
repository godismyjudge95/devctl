//go:build integration

package apitest

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	fakeTailscaleBin    = "/usr/local/bin/tailscale"
	fakeTailscaleLog    = "/tmp/fake-tailscale.log"
	fakeTailscaleStatus = "/tmp/fake-tailscale-status.json"
)

type tailnetSite struct {
	Site
	Tailnet *struct {
		Port      int    `json:"port"`
		LocalPort int    `json:"local_port"`
		URL       string `json:"url"`
	} `json:"tailnet"`
}

// installFakeTailscale puts a tailscale on the daemon's PATH that logs its
// args and prints fakeTailscaleStatus for "status --json".
func installFakeTailscale(t *testing.T, status string) {
	t.Helper()
	if _, err := os.Stat(fakeTailscaleBin); err == nil {
		t.Skip("a real tailscale is installed in the test machine")
	}
	script := "#!/bin/sh\necho \"$*\" >> " + fakeTailscaleLog + "\n[ \"$1\" = status ] && cat " + fakeTailscaleStatus + "\nexit 0\n"
	if err := os.WriteFile(fakeTailscaleBin, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{fakeTailscaleLog, fakeTailscaleStatus} {
		if err := os.WriteFile(f, nil, 0666); err != nil {
			t.Fatal(err)
		}
		_ = os.Chmod(f, 0666)
	}
	setFakeTailscaleStatus(t, status)
	t.Cleanup(func() {
		os.Remove(fakeTailscaleBin)
		os.Remove(fakeTailscaleLog)
		os.Remove(fakeTailscaleStatus)
	})
}

func setFakeTailscaleStatus(t *testing.T, status string) {
	t.Helper()
	if err := os.WriteFile(fakeTailscaleStatus, []byte(status), 0666); err != nil {
		t.Fatal(err)
	}
}

func fakeTailscaleCalls() string {
	b, _ := os.ReadFile(fakeTailscaleLog)
	return string(b)
}

const runningWithHTTPS = `{"BackendState":"Running","Self":{"DNSName":"dmac.tail0.ts.net."},"CertDomains":["dmac.tail0.ts.net"]}`

// TestTailnet_PublishesTheSiteOnALoopbackPort publishes a proxy site on the
// tailnet: Caddy serves it on a loopback port for any Host, and tailscale
// serve gets that port.
func TestTailnet_PublishesTheSiteOnALoopbackPort(t *testing.T) {
	installFakeTailscale(t, `{"BackendState":"Running","Self":{"DNSName":"dmac.tail0.ts.net."}}`)
	port := startUpstream(t, "tailnet")
	const domain = "tailnet-go.test"
	deleteSiteByDomain(t, domain)
	body, status := httpPost(t, "/api/sites", map[string]any{"domain": domain, "proxy": map[string]any{"upstream": "127.0.0.1:" + strconv.Itoa(port)}})
	if status != http.StatusCreated {
		t.Fatalf("create proxy site: %d %s", status, body)
	}
	site := decodeJSON[tailnetSite](t, body)
	t.Cleanup(func() { httpDelete(t, "/api/sites/"+site.ID) })

	if body, status := httpPut(t, "/api/sites/"+site.ID+"/tailnet", map[string]any{}); status != http.StatusBadRequest || !strings.Contains(string(body), "HTTPS Certificates") {
		t.Errorf("tailnet without HTTPS certificates: %d %s, want 400 naming the admin setting", status, body)
	}

	setFakeTailscaleStatus(t, runningWithHTTPS)
	body, status = httpPut(t, "/api/sites/"+site.ID+"/tailnet", map[string]any{})
	if status != http.StatusOK {
		t.Fatalf("publish: %d %s", status, body)
	}
	pub := decodeJSON[tailnetSite](t, body)
	if pub.Tailnet == nil || pub.Tailnet.Port != 443 || pub.Tailnet.URL != "https://dmac.tail0.ts.net" || pub.Tailnet.LocalPort == 0 {
		t.Fatalf("tailnet = %+v", pub.Tailnet)
	}
	local := "127.0.0.1:" + strconv.Itoa(pub.Tailnet.LocalPort)
	if want := "serve --bg --yes --https=443 http://" + local; !strings.Contains(fakeTailscaleCalls(), want) {
		t.Errorf("tailscale calls:\n%s\nwant %q", fakeTailscaleCalls(), want)
	}

	t.Log("the loopback server reaches the site for the tailnet Host and keeps X-Forwarded-Proto")
	req, _ := http.NewRequest(http.MethodGet, "http://"+local+"/", nil)
	req.Host = "dmac.tail0.ts.net"
	req.Header.Set("X-Forwarded-Proto", "https")
	var seen seenRequest
	pollUntil(t, "the tailnet listener to answer", 10*time.Second, func() bool {
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return json.Unmarshal(b, &seen) == nil && seen.Marker == "tailnet"
	})
	if seen.XFProt != "https" || seen.XFHost != "dmac.tail0.ts.net" {
		t.Errorf("upstream saw %+v, want X-Forwarded-Proto https and X-Forwarded-Host dmac.tail0.ts.net", seen)
	}

	t.Log("a second site cannot take the same tailnet port")
	other, status := httpPost(t, "/api/sites", map[string]any{"domain": "tailnet-other-go.test", "proxy": map[string]any{"upstream": "127.0.0.1:1"}})
	if status != http.StatusCreated {
		t.Fatalf("create second site: %d %s", status, other)
	}
	os2 := decodeJSON[tailnetSite](t, other)
	t.Cleanup(func() { httpDelete(t, "/api/sites/"+os2.ID) })
	if body, status := httpPut(t, "/api/sites/"+os2.ID+"/tailnet", map[string]any{"port": 443}); status != http.StatusConflict {
		t.Errorf("same port: %d %s, want 409", status, body)
	}
	body, status = httpPut(t, "/api/sites/"+os2.ID+"/tailnet", map[string]any{"port": 8443})
	if status != http.StatusOK || decodeJSON[tailnetSite](t, body).Tailnet.URL != "https://dmac.tail0.ts.net:8443" {
		t.Errorf("port 8443: %d %s", status, body)
	}
	t.Log("deleting a published site stops its tailscale serve")
	httpDelete(t, "/api/sites/"+os2.ID)
	if !strings.Contains(fakeTailscaleCalls(), "serve --yes --https=8443 off") {
		t.Errorf("tailscale calls after delete:\n%s", fakeTailscaleCalls())
	}

	body, status = httpDelete(t, "/api/sites/"+site.ID+"/tailnet")
	if status != http.StatusOK || decodeJSON[tailnetSite](t, body).Tailnet != nil {
		t.Fatalf("unpublish: %d %s", status, body)
	}
	if !strings.Contains(fakeTailscaleCalls(), "serve --yes --https=443 off") {
		t.Errorf("tailscale calls:\n%s", fakeTailscaleCalls())
	}
	pollUntil(t, "the loopback listener to close", 10*time.Second, func() bool {
		c, err := net.DialTimeout("tcp", local, time.Second)
		if err == nil {
			c.Close()
		}
		return err != nil
	})
}
