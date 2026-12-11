package api

import (
	"database/sql"
	"errors"
	"net/http"
	"path/filepath"

	"github.com/danielgormly/devctl/php"
)

// phpCLIResponse tells bin/php which wrapper to exec for a directory.
type phpCLIResponse struct {
	Version string `json:"version"`
	Site    string `json:"site"`
	Bin     string `json:"bin"`
}

// handleGetPHPCLI answers GET /api/php/cli?dir=<absolute path>.
func (s *Server) handleGetPHPCLI(w http.ResponseWriter, r *http.Request) {
	dir := r.URL.Query().Get("dir")
	if !filepath.IsAbs(dir) {
		writeError(w, "dir must be an absolute path", http.StatusBadRequest)
		return
	}
	sites, err := s.queries.GetAllSites(r.Context())
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	setting, err := s.queries.GetSetting(r.Context(), "default_php_version")
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	versions, err := php.CLIVersions(s.serverRoot)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	choice, err := php.CLIFor(dir, sites, setting, versions)
	if err != nil {
		writeError(w, err.Error(), http.StatusConflict)
		return
	}
	writeJSON(w, phpCLIResponse{
		Version: choice.Version,
		Site:    choice.Site,
		Bin:     php.CLIWrapperPath(s.serverRoot, choice.Version),
	})
}
