// Package tailnet publishes a local port on this machine's Tailscale name
// with HTTPS, through the tailscale CLI (tailscale serve). Tailscale issues
// the certificate and listens on the tailnet only, so a phone on the tailnet
// reaches a dev site that is not on the LAN.
package tailnet

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// macAppCLI is the CLI inside the Tailscale app for macOS, for a Mac where
// the CLI is not on PATH.
const macAppCLI = "/Applications/Tailscale.app/Contents/MacOS/Tailscale"

// ErrNotInstalled is returned when no tailscale CLI is found.
var ErrNotInstalled = errors.New("tailscale is not installed. Install it from https://tailscale.com/download and sign in")

// CLI runs the tailscale command at Bin.
type CLI struct {
	Bin string
}

// Find looks for tailscale on path, then in the Tailscale app for macOS.
func Find(path string) (CLI, error) {
	for _, dir := range filepath.SplitList(path) {
		p := filepath.Join(dir, "tailscale")
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() && fi.Mode()&0111 != 0 {
			return CLI{Bin: p}, nil
		}
	}
	if _, err := os.Stat(macAppCLI); err == nil {
		return CLI{Bin: macAppCLI}, nil
	}
	return CLI{}, ErrNotInstalled
}

// Node is this machine on the tailnet.
type Node struct {
	// Name is the MagicDNS name, without the trailing dot.
	Name string
	// HTTPS is true when the tailnet issues certificates (HTTPS is on in
	// the DNS page of the admin console).
	HTTPS bool
}

// Self reads this machine's tailnet name.
func (c CLI) Self(ctx context.Context) (Node, error) {
	out, err := c.run(ctx, "status", "--json")
	if err != nil {
		return Node{}, err
	}
	var st struct {
		BackendState string
		Self         struct{ DNSName string }
		CertDomains  []string
	}
	if err := json.Unmarshal(out, &st); err != nil {
		return Node{}, fmt.Errorf("tailscale status: %w", err)
	}
	if st.BackendState != "Running" {
		return Node{}, fmt.Errorf("tailscale is %s, not connected. Open Tailscale and sign in", strings.ToLower(st.BackendState))
	}
	name := strings.TrimSuffix(st.Self.DNSName, ".")
	if name == "" {
		return Node{}, errors.New("this machine has no tailnet DNS name. Turn on MagicDNS in the Tailscale admin console")
	}
	return Node{Name: name, HTTPS: len(st.CertDomains) > 0}, nil
}

// Serve publishes http://127.0.0.1:localPort as https://<name>:httpsPort on
// the tailnet. tailscaled keeps the setting across restarts.
func (c CLI) Serve(ctx context.Context, httpsPort, localPort int) error {
	_, err := c.run(ctx, "serve", "--bg", "--yes", "--https="+strconv.Itoa(httpsPort), "http://127.0.0.1:"+strconv.Itoa(localPort))
	return err
}

// Unserve removes what Serve published on httpsPort.
func (c CLI) Unserve(ctx context.Context, httpsPort int) error {
	_, err := c.run(ctx, "serve", "--yes", "--https="+strconv.Itoa(httpsPort), "off")
	return err
}

func (c CLI) run(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, c.Bin, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(string(out))
		}
		return nil, fmt.Errorf("tailscale %s: %v: %s", args[0], err, msg)
	}
	return out, nil
}

// URL is the address of httpsPort on the tailnet name.
func URL(name string, httpsPort int) string {
	if httpsPort == 443 {
		return "https://" + name
	}
	return "https://" + name + ":" + strconv.Itoa(httpsPort)
}
