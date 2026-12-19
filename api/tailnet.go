package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"

	dbq "github.com/danielgormly/devctl/db/queries"
	"github.com/danielgormly/devctl/internal/loginpath"
	"github.com/danielgormly/devctl/sites"
	"github.com/danielgormly/devctl/tailnet"
)

// tailscaleCLI finds the tailscale command on the user's PATH.
func tailscaleCLI() (tailnet.CLI, error) {
	return tailnet.Find(loginpath.Join(loginpath.Get(), os.Getenv("PATH")))
}

// PUT /api/sites/{id}/tailnet publishes the site with HTTPS on this
// machine's tailnet name. Body {"port": 443} picks the HTTPS port; 443 is
// the default.
func (s *Server) handlePublishTailnet(w http.ResponseWriter, r *http.Request) {
	site, err := s.queries.GetSite(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, "site not found", http.StatusNotFound)
		return
	}
	var req struct {
		Port int `json:"port"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	if req.Port == 0 {
		req.Port = 443
	}
	if req.Port < 1 || req.Port > 65535 {
		writeError(w, "port must be between 1 and 65535", http.StatusBadRequest)
		return
	}

	all, err := s.queries.GetAllSites(r.Context())
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for _, other := range all {
		if t := sites.TailnetFromSettings(other.Settings); t != nil && t.Port == req.Port && other.ID != site.ID {
			writeError(w, other.Domain+" already uses tailnet port "+strconv.Itoa(req.Port)+". Pick another port", http.StatusConflict)
			return
		}
	}

	ts, err := tailscaleCLI()
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	node, err := ts.Self(r.Context())
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	if !node.HTTPS {
		writeError(w, "the tailnet does not issue HTTPS certificates. Turn on HTTPS Certificates in the DNS page of the Tailscale admin console (https://login.tailscale.com/admin/dns), then try again", http.StatusBadRequest)
		return
	}

	prev := sites.TailnetFromSettings(site.Settings)
	t := &sites.Tailnet{Port: req.Port, URL: tailnet.URL(node.Name, req.Port)}
	if prev != nil {
		t.LocalPort = prev.LocalPort
	} else if t.LocalPort, err = freeLoopbackPort(); err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	updated, err := s.setSiteTailnet(r.Context(), site, t)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if prev != nil && prev.Port != t.Port {
		_ = ts.Unserve(r.Context(), prev.Port)
	}
	if err := ts.Serve(r.Context(), t.Port, t.LocalPort); err != nil {
		_, _ = s.setSiteTailnet(r.Context(), updated, prev)
		writeError(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, s.siteView(updated))
}

// DELETE /api/sites/{id}/tailnet stops publishing the site on the tailnet.
func (s *Server) handleUnpublishTailnet(w http.ResponseWriter, r *http.Request) {
	site, err := s.queries.GetSite(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, "site not found", http.StatusNotFound)
		return
	}
	t := sites.TailnetFromSettings(site.Settings)
	if t == nil {
		writeError(w, site.Domain+" is not on the tailnet", http.StatusBadRequest)
		return
	}
	if ts, err := tailscaleCLI(); err == nil {
		if err := ts.Unserve(r.Context(), t.Port); err != nil {
			log.Printf("tailnet: %s: %v", site.Domain, err)
		}
	}
	updated, err := s.setSiteTailnet(r.Context(), site, nil)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, s.siteView(updated))
}

// RemoveTailnet stops publishing a site that is being deleted. The Caddy
// server goes with the vhost.
func (s *Server) RemoveTailnet(ctx context.Context, siteID string) {
	site, err := s.queries.GetSite(ctx, siteID)
	if err != nil {
		return
	}
	t := sites.TailnetFromSettings(site.Settings)
	if t == nil {
		return
	}
	ts, err := tailscaleCLI()
	if err == nil {
		err = ts.Unserve(ctx, t.Port)
	}
	if err != nil {
		log.Printf("tailnet: %s: %v", site.Domain, err)
	}
}

// setSiteTailnet stores t (nil removes it) and syncs the site's Caddy
// servers.
func (s *Server) setSiteTailnet(ctx context.Context, site dbq.Site, t *sites.Tailnet) (dbq.Site, error) {
	settings, err := sites.SettingsWithTailnet(site.Settings, t)
	if err != nil {
		return dbq.Site{}, err
	}
	p := siteParams(site)
	p.Settings = settings
	updated, err := s.queries.UpdateSite(ctx, p)
	if err != nil {
		return dbq.Site{}, err
	}
	return updated, s.caddy.UpsertVhost(sites.VhostFromSite(updated, s.serverRoot))
}

// freeLoopbackPort asks the OS for a free port on 127.0.0.1.
func freeLoopbackPort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}
