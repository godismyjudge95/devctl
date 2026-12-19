package api

import (
	"context"
	"encoding/json"
	"net/http"

	dbq "github.com/danielgormly/devctl/db/queries"
	"github.com/danielgormly/devctl/sites"
)

// PUT /api/sites/{id}/proxy makes a site a proxy site, or changes its
// upstream. A PHP site keeps its domain, aliases, TLS, project directory, and
// workers; only Caddy's handler changes.
func (s *Server) handleSetSiteProxy(w http.ResponseWriter, r *http.Request) {
	site, err := s.queries.GetSite(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, "site not found", http.StatusNotFound)
		return
	}
	var p sites.Proxy
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeError(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err := sites.ValidateProxyDomain(site.Domain); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	updated, err := s.setSiteProxy(r.Context(), site, &p)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, s.siteView(updated))
}

// DELETE /api/sites/{id}/proxy makes a proxy site with a project directory a
// PHP site again. A proxy site without one has nothing to serve; delete it.
func (s *Server) handleRemoveSiteProxy(w http.ResponseWriter, r *http.Request) {
	site, err := s.queries.GetSite(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, "site not found", http.StatusNotFound)
		return
	}
	if sites.ProxyFromSettings(site.Settings) == nil {
		writeError(w, site.Domain+" is not a proxy site", http.StatusBadRequest)
		return
	}
	if site.RootPath == "" {
		writeError(w, site.Domain+" has no project directory to serve. Delete the site instead", http.StatusBadRequest)
		return
	}
	updated, err := s.setSiteProxy(r.Context(), site, nil)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, s.siteView(updated))
}

// setSiteProxy stores p as the site's proxy (nil removes it) and syncs Caddy
// and PHP-FPM.
func (s *Server) setSiteProxy(ctx context.Context, site dbq.Site, p *sites.Proxy) (dbq.Site, error) {
	settings, err := sites.SettingsWithProxy(site.Settings, p)
	if err != nil {
		return dbq.Site{}, err
	}
	params := siteParams(site)
	params.Settings = settings
	return s.saveSite(ctx, params)
}

// siteParams are the update params that store site unchanged.
func siteParams(site dbq.Site) dbq.UpdateSiteParams {
	return dbq.UpdateSiteParams{
		Domain:       site.Domain,
		RootPath:     site.RootPath,
		PhpVersion:   site.PhpVersion,
		Aliases:      site.Aliases,
		SpxEnabled:   site.SpxEnabled,
		Https:        site.Https,
		Cors:         site.Cors,
		Settings:     site.Settings,
		PublicDir:    site.PublicDir,
		IsGitRepo:    site.IsGitRepo,
		GitRemoteUrl: site.GitRemoteUrl,
		Framework:    site.Framework,
		ID:           site.ID,
	}
}
