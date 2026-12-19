package api

import (
	"context"
	"database/sql"
	"embed"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/danielgormly/devctl/database"
	dbq "github.com/danielgormly/devctl/db/queries"
	"github.com/danielgormly/devctl/dist"
	"github.com/danielgormly/devctl/dumps"
	"github.com/danielgormly/devctl/elevate"
	"github.com/danielgormly/devctl/install"
	"github.com/danielgormly/devctl/internal/versioncache"
	"github.com/danielgormly/devctl/paths"
	"github.com/danielgormly/devctl/php"
	"github.com/danielgormly/devctl/services"
	"github.com/danielgormly/devctl/share"
	"github.com/danielgormly/devctl/sites"
	"github.com/danielgormly/devctl/workers"
)

// Server is the HTTP server that serves the API and embedded frontend.
type Server struct {
	db          *sql.DB
	queries     *dbq.Queries
	registry    *services.Registry
	manager     *services.Manager
	supervisor  *services.Supervisor
	poller      *services.Poller
	dumps       *dumps.Server
	caddy       *sites.CaddyClient
	siteManager *sites.Manager
	installers  map[string]install.Installer
	workers     *workers.Manager
	serverRoot  string // absolute path to the devctl server directory
	siteUser    string // OS username of the non-root site user (e.g. "daniel")
	siteHome    string // home directory of the non-root site user (e.g. "/home/daniel")
	devctlAddr  string // listen address passed to EnsureHTTPServer (e.g. "127.0.0.1:4000")
	mux         *http.ServeMux
	uiFS        embed.FS

	// versions caches the most recently fetched latest version string for
	// services and helpers, keyed by ID.
	versions *versioncache.Cache

	// selfVersion is the version compiled into this binary (e.g. "v0.3.0" or "dev").
	selfVersion string

	// latestSelfVersion caches the most recently fetched latest devctl release
	// tag from GitHub. Protected by latestSelfVersionMu.
	latestSelfVersionMu sync.RWMutex
	latestSelfVersion   string

	phpManifestMu sync.RWMutex
	phpManifest   *php.ReleaseManifest

	dbPool *database.Pool

	// elevateClient is shared so doctor pings reuse one keep-alive connection.
	elevateClient *elevate.DaemonClient

	shares *share.Manager
}

// NewServer creates and configures the HTTP server.
func NewServer(
	db *sql.DB,
	registry *services.Registry,
	manager *services.Manager,
	supervisor *services.Supervisor,
	poller *services.Poller,
	dumpsServer *dumps.Server,
	caddyClient *sites.CaddyClient,
	siteManager *sites.Manager,
	installers map[string]install.Installer,
	workersMgr *workers.Manager,
	uiFS embed.FS,
	serverRoot string,
	siteUser string,
	siteHome string,
	devctlAddr string,
	selfVersion string,
) *Server {
	s := &Server{
		db:            db,
		queries:       dbq.New(db),
		registry:      registry,
		manager:       manager,
		supervisor:    supervisor,
		poller:        poller,
		dumps:         dumpsServer,
		caddy:         caddyClient,
		siteManager:   siteManager,
		installers:    installers,
		workers:       workersMgr,
		serverRoot:    serverRoot,
		siteUser:      siteUser,
		siteHome:      siteHome,
		devctlAddr:    devctlAddr,
		mux:           http.NewServeMux(),
		uiFS:          uiFS,
		versions:      versioncache.New(),
		selfVersion:   selfVersion,
		dbPool:        database.NewPool(),
		elevateClient: elevate.NewDaemonClient(serverRoot),
		shares:        share.NewManager(share.Cloudflared(filepath.Join(paths.BinDir(serverRoot), "cloudflared"), dist.HTTPSPort())),
	}
	s.registerRoutes()
	return s
}

func (s *Server) SetPHPLatestManifest(manifest *php.ReleaseManifest) {
	s.phpManifestMu.Lock()
	s.phpManifest = manifest
	s.phpManifestMu.Unlock()
}

func (s *Server) GetPHPLatestManifest() *php.ReleaseManifest {
	s.phpManifestMu.RLock()
	defer s.phpManifestMu.RUnlock()
	if s.phpManifest == nil {
		return nil
	}
	clone := *s.phpManifest
	return &clone
}

func (s *Server) registerRoutes() {
	// Services
	s.mux.HandleFunc("GET /api/services", s.handleGetServices)
	s.mux.HandleFunc("POST /api/services/{id}/start", s.handleServiceStart)
	s.mux.HandleFunc("POST /api/services/{id}/stop", s.handleServiceStop)
	s.mux.HandleFunc("POST /api/services/{id}/restart", s.handleServiceRestart)
	s.mux.HandleFunc("POST /api/services/{id}/install", s.handleServiceInstall)
	s.mux.HandleFunc("DELETE /api/services/{id}", s.handleServicePurge)
	s.mux.HandleFunc("GET /api/services/{id}/logs", s.handleServiceLogs)
	s.mux.HandleFunc("DELETE /api/services/{id}/logs", s.handleClearServiceLogs)
	s.mux.HandleFunc("GET /api/services/{id}/credentials", s.handleServiceCredentials)
	s.mux.HandleFunc("GET /api/services/{id}/details", s.handleGetServiceDetails)
	s.mux.HandleFunc("GET /api/services/{id}/settings", s.handleGetServiceSettings)
	s.mux.HandleFunc("PUT /api/services/{id}/settings", s.handlePutServiceSettings)
	s.mux.HandleFunc("GET /api/postgres/extensions", s.handleGetPostgresExtensions)
	s.mux.HandleFunc("POST /api/postgres/extensions/ensure", s.handleEnsurePostgresExtensions)
	s.mux.HandleFunc("GET /api/services/{id}/config/{file}", s.handleGetServiceConfig)
	s.mux.HandleFunc("PUT /api/services/{id}/config/{file}", s.handlePutServiceConfig)
	s.mux.HandleFunc("POST /api/services/{id}/update", s.handleServiceUpdate)
	s.mux.HandleFunc("GET /api/services/events", s.handleServiceEvents)

	// Helpers (downloaded CLI binaries)
	s.mux.HandleFunc("GET /api/helpers", s.handleGetHelpers)
	s.mux.HandleFunc("POST /api/helpers/{id}/install", s.handleHelperInstall)
	s.mux.HandleFunc("POST /api/helpers/{id}/update", s.handleHelperUpdate)
	s.mux.HandleFunc("DELETE /api/helpers/{id}", s.handleHelperUninstall)

	// Node.js (fnm)
	s.mux.HandleFunc("GET /api/node", s.handleGetNode)
	s.mux.HandleFunc("POST /api/node/install", s.handleNodeInstall)
	s.mux.HandleFunc("DELETE /api/node/versions/{version}", s.handleNodeUninstall)

	// Logs
	s.mux.HandleFunc("GET /api/logs", s.handleGetLogs)
	s.mux.HandleFunc("GET /api/logs/{id}/tail", s.handleGetLogTail)
	s.mux.HandleFunc("GET /api/logs/{id}", s.handleGetLogStream)
	s.mux.HandleFunc("DELETE /api/logs/{id}", s.handleClearLog)

	// Sites
	s.mux.HandleFunc("GET /api/sites/detect", s.handleDetectSite)
	s.mux.HandleFunc("POST /api/sites/refresh-metadata", s.handleRefreshSiteMetadata)
	s.mux.HandleFunc("GET /api/sites", s.handleGetSites)
	s.mux.HandleFunc("POST /api/sites", s.handleCreateSite)
	s.mux.HandleFunc("GET /api/sites/templates", s.handleGetSiteTemplates)
	s.mux.HandleFunc("POST /api/sites/new", s.handleNewSite)
	s.mux.HandleFunc("GET /api/sites/{id}", s.handleGetSite)
	s.mux.HandleFunc("PUT /api/sites/{id}", s.handleUpdateSite)
	s.mux.HandleFunc("DELETE /api/sites/{id}", s.handleDeleteSite)
	s.mux.HandleFunc("POST /api/sites/{id}/spx/enable", s.handleSPXEnable)
	s.mux.HandleFunc("POST /api/sites/{id}/spx/disable", s.handleSPXDisable)
	s.mux.HandleFunc("PUT /api/sites/{id}/node", s.handleSetSiteNode)
	s.mux.HandleFunc("PUT /api/sites/{id}/proxy", s.handleSetSiteProxy)
	s.mux.HandleFunc("DELETE /api/sites/{id}/proxy", s.handleRemoveSiteProxy)
	s.mux.HandleFunc("PUT /api/sites/{id}/tailnet", s.handlePublishTailnet)
	s.mux.HandleFunc("DELETE /api/sites/{id}/tailnet", s.handleUnpublishTailnet)
	s.mux.HandleFunc("POST /api/sites/{id}/share", s.handleShareSite)
	s.mux.HandleFunc("DELETE /api/sites/{id}/share", s.handleUnshareSite)
	s.mux.HandleFunc("GET /api/shares", s.handleGetShares)
	s.mux.HandleFunc("POST /api/sites/{id}/config/init", s.handleInitProjectConfig)
	s.mux.HandleFunc("GET /api/project-config/schema", s.handleProjectConfigSchema)
	// Workers
	s.mux.HandleFunc("GET /api/workers", s.handleListWorkers)
	s.mux.HandleFunc("POST /api/workers", s.handleCreateWorker)
	s.mux.HandleFunc("GET /api/workers/{id}", s.handleGetWorker)
	s.mux.HandleFunc("DELETE /api/workers/{id}", s.handleDeleteWorker)
	s.mux.HandleFunc("POST /api/workers/{id}/start", s.workerAction(s.workers.Start))
	s.mux.HandleFunc("POST /api/workers/{id}/stop", s.workerAction(s.workers.Stop))
	s.mux.HandleFunc("POST /api/workers/{id}/restart", s.workerAction(s.workers.Restart))
	// Worktrees
	s.mux.HandleFunc("GET /api/sites/{id}/branches", s.handleGetSiteBranches)
	s.mux.HandleFunc("GET /api/sites/{id}/worktree-config", s.handleGetWorktreeConfig)
	s.mux.HandleFunc("PUT /api/sites/{id}/worktree-config", s.handlePutWorktreeConfig)
	s.mux.HandleFunc("GET /api/sites/{id}/worktrees", s.handleGetSiteWorktrees)
	s.mux.HandleFunc("POST /api/sites/{id}/worktrees", s.handleCreateWorktree)
	s.mux.HandleFunc("DELETE /api/sites/{id}/worktrees/{worktreeId}", s.handleRemoveWorktree)

	// PHP
	s.mux.HandleFunc("GET /api/php/versions", s.handleGetPHPVersions)
	s.mux.HandleFunc("GET /api/php/cli", s.handleGetPHPCLI)
	s.mux.HandleFunc("POST /api/php/versions/{ver}/install", s.handleInstallPHP)
	s.mux.HandleFunc("DELETE /api/php/versions/{ver}", s.handleUninstallPHP)
	s.mux.HandleFunc("POST /api/php/versions/{ver}/start", s.handlePHPFPMStart)
	s.mux.HandleFunc("POST /api/php/versions/{ver}/stop", s.handlePHPFPMStop)
	s.mux.HandleFunc("POST /api/php/versions/{ver}/restart", s.handlePHPFPMRestart)
	s.mux.HandleFunc("PUT /api/php/versions/{ver}/xdebug", s.handleSetPHPXdebug)
	s.mux.HandleFunc("GET /api/php/settings", s.handleGetPHPSettings)
	s.mux.HandleFunc("PUT /api/php/settings", s.handleSetPHPSettings)
	s.mux.HandleFunc("GET /api/php/ini", s.handleListPHPIni)
	s.mux.HandleFunc("PUT /api/php/ini/{scope}/{key}", s.handleSetPHPIni)
	s.mux.HandleFunc("DELETE /api/php/ini/{scope}/{key}", s.handleUnsetPHPIni)
	s.mux.HandleFunc("GET /api/php/versions/{ver}/config/{file}", s.handleGetPHPConfig)
	s.mux.HandleFunc("PUT /api/php/versions/{ver}/config/{file}", s.handleSetPHPConfig)

	// Dumps
	s.mux.HandleFunc("GET /api/dumps", s.handleGetDumps)
	s.mux.HandleFunc("DELETE /api/dumps", s.handleClearDumps)
	s.mux.HandleFunc("GET /ws/dumps", s.handleDumpsWS)

	// Request inspector
	s.mux.HandleFunc("GET /api/requests", s.handleListRequests)
	s.mux.HandleFunc("DELETE /api/requests", s.handleClearRequests)
	s.mux.HandleFunc("GET /api/requests/{id}", s.handleGetRequest)
	s.mux.HandleFunc("GET /ws/requests", s.handleRequestsWS)

	// SPX profiler
	s.mux.HandleFunc("GET /api/spx/profiles", s.handleGetSpxProfiles)
	s.mux.HandleFunc("DELETE /api/spx/profiles", s.handleClearSpxProfiles)
	s.mux.HandleFunc("GET /api/spx/profiles/{key}/speedscope", s.handleGetSpxSpeedscope)
	s.mux.HandleFunc("GET /api/spx/profiles/{key}", s.handleGetSpxProfile)
	s.mux.HandleFunc("DELETE /api/spx/profiles/{key}", s.handleDeleteSpxProfile)

	// TLS
	s.mux.HandleFunc("GET /api/tls/cert", s.handleTLSCert)
	s.mux.HandleFunc("POST /api/tls/trust", s.handleTLSTrust)

	// Settings
	s.mux.HandleFunc("GET /api/settings", s.handleGetSettings)
	s.mux.HandleFunc("GET /api/settings/resolved", s.handleGetResolvedSettings)
	s.mux.HandleFunc("PUT /api/settings", s.handlePutSettings)
	s.mux.HandleFunc("POST /api/restart", s.handleRestart)

	// DNS
	s.mux.HandleFunc("GET /api/dns/detect-ip", s.handleDNSDetectIP)
	s.mux.HandleFunc("GET /api/dns/setup", s.handleDNSCheckSetup)
	s.mux.HandleFunc("POST /api/dns/setup", s.handleDNSSetup)
	s.mux.HandleFunc("DELETE /api/dns/setup", s.handleDNSTeardown)

	// Mail — config must be registered before the catch-all proxy.
	s.mux.HandleFunc("GET /api/mail/config", s.handleMailConfig)
	s.mux.HandleFunc("/api/mail/", s.handleMailProxy)
	s.mux.HandleFunc("GET /ws/mail", s.handleMailWS)

	// Databases — built-in explorer.
	s.mux.HandleFunc("GET /api/databases", s.handleListDBEngines)
	s.mux.HandleFunc("GET /api/databases/{engine}/databases", s.handleListDBCatalogs)
	s.mux.HandleFunc("POST /api/databases/{engine}/databases", s.handleCreateDBCatalog)
	s.mux.HandleFunc("DELETE /api/databases/{engine}/databases/{name}", s.handleDropDBCatalog)
	s.mux.HandleFunc("GET /api/databases/{engine}/tables", s.handleListDBTables)
	s.mux.HandleFunc("POST /api/databases/{engine}/tables", s.handleCreateDBTable)
	s.mux.HandleFunc("DELETE /api/databases/{engine}/tables", s.handleDropDBTable)
	s.mux.HandleFunc("GET /api/databases/{engine}/structure", s.handleDBStructure)
	s.mux.HandleFunc("GET /api/databases/{engine}/rows", s.handleDBRows)
	s.mux.HandleFunc("POST /api/databases/{engine}/rows", s.handleInsertDBRow)
	s.mux.HandleFunc("PUT /api/databases/{engine}/rows", s.handleUpdateDBRow)
	s.mux.HandleFunc("DELETE /api/databases/{engine}/rows", s.handleDeleteDBRows)
	s.mux.HandleFunc("POST /api/databases/{engine}/truncate", s.handleTruncateDBTable)
	s.mux.HandleFunc("POST /api/databases/{engine}/query", s.handleDBQuery)
	s.mux.HandleFunc("POST /api/databases/{engine}/databases/rename", s.handleRenameDBCatalog)
	s.mux.HandleFunc("POST /api/databases/{engine}/databases/duplicate", s.handleDuplicateDBCatalog)
	s.mux.HandleFunc("POST /api/databases/{engine}/databases/{name}/import", s.handleImportDatabase)
	s.mux.HandleFunc("GET /api/databases/{engine}/databases/{name}/export", s.handleExportDatabase)
	s.mux.HandleFunc("POST /api/databases/{engine}/tables/rename", s.handleRenameDBTable)
	s.mux.HandleFunc("POST /api/databases/{engine}/tables/duplicate", s.handleDuplicateDBTable)
	s.mux.HandleFunc("POST /api/databases/{engine}/columns", s.handleAddDBColumn)
	s.mux.HandleFunc("PUT /api/databases/{engine}/columns", s.handleAlterDBColumn)
	s.mux.HandleFunc("DELETE /api/databases/{engine}/columns", s.handleDropDBColumn)
	s.mux.HandleFunc("POST /api/databases/{engine}/columns/rename", s.handleRenameDBColumn)
	s.mux.HandleFunc("POST /api/databases/{engine}/export", s.handleExportDB)

	// MaxIO — presign must be registered before the catch-all proxy.
	s.mux.HandleFunc("GET /api/maxio/presign", s.handleMaxIOPresign)
	s.mux.HandleFunc("POST /api/maxio/cors/sync", s.handleMaxIOCORSSync)
	s.mux.HandleFunc("GET /api/maxio/buckets/{bucket}/visibility", s.handleGetMaxIOBucketVisibility)
	s.mux.HandleFunc("PUT /api/maxio/buckets/{bucket}/visibility", s.handlePutMaxIOBucketVisibility)
	s.mux.HandleFunc("/api/maxio/s3/", s.handleMaxIOS3Proxy)

	// Doctor
	s.mux.HandleFunc("GET /api/doctor", s.handleGetDoctor)
	s.mux.HandleFunc("POST /api/doctor/fix", s.handleDoctorFix)

	// Self-update
	s.mux.HandleFunc("GET /api/self/update/status", s.handleGetSelfUpdateStatus)
	s.mux.HandleFunc("POST /api/self/update/check", s.handleCheckSelfUpdate)
	s.mux.HandleFunc("POST /api/self/update/apply", s.handleApplySelfUpdate)

	// /_testing/ — debug/test endpoints. Only registered when DEVCTL_TESTING=true.
	// These routes are used by integration tests to inject state without hitting
	// external services (e.g. fake a newer upstream version to trigger update_available).
	if os.Getenv("DEVCTL_TESTING") == "true" {
		s.mux.HandleFunc("POST /_testing/services/{id}/latest-version", s.handleTestingSetLatestVersion)
		s.mux.HandleFunc("POST /_testing/helpers/{id}/latest-version", s.handleTestingSetLatestVersion)
		s.mux.HandleFunc("POST /_testing/self/latest-version", s.handleTestingSetSelfLatestVersion)
	}

	// Serve embedded Vue SPA — must be last.
	// Speedscope static assets are served explicitly to prevent the SPA
	// catch-all from intercepting /speedscope/* requests.
	s.mux.HandleFunc("/speedscope/", s.handleSpeedscope)

	// Catch-all for unknown /api/* routes — must be before the SPA handler.
	s.mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	// Serve embedded Vue SPA — must be last.
	s.mux.HandleFunc("/", s.handleSPA)
}

// handler rejects writes that a browser marks as cross-origin, same-site
// *.test pages included, so a page the developer visits cannot change local
// state. The dashboard always reaches the daemon with its own Host (Caddy and
// the Vite proxy keep it), so no trusted origins are needed. The CLI sends
// neither Origin nor Sec-Fetch-Site and passes.
func (s *Server) handler() http.Handler {
	return http.NewCrossOriginProtection().Handler(s.mux)
}

// Listen starts the HTTP server on the given address and shuts down cleanly
// when ctx is cancelled.
func (s *Server) Listen(ctx context.Context, addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	log.Printf("devctl listening on http://%s", ln.Addr())

	srv := &http.Server{Handler: s.handler()}

	// Shut down when the context is done.
	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutCtx); err != nil {
			log.Printf("devctl: shutdown: %v", err)
		}
	}()

	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// handleSpeedscope serves the embedded speedscope static assets under /speedscope/.
// A dedicated handler is needed so the SPA catch-all does not intercept these paths.
func (s *Server) handleSpeedscope(w http.ResponseWriter, r *http.Request) {
	sub, err := fs.Sub(s.uiFS, "ui/dist/speedscope")
	if err != nil {
		http.Error(w, "speedscope assets not built", http.StatusInternalServerError)
		return
	}
	http.StripPrefix("/speedscope/", http.FileServer(http.FS(sub))).ServeHTTP(w, r)
}
func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	sub, err := fs.Sub(s.uiFS, "ui/dist")
	if err != nil {
		http.Error(w, "ui not built", http.StatusInternalServerError)
		return
	}

	fsrv := http.FileServer(http.FS(sub))

	// Try to serve the file; if not found, serve index.html (SPA fallback).
	_, statErr := fs.Stat(sub, r.URL.Path[1:])
	if r.URL.Path != "/" && statErr != nil {
		// Serve index.html for all SPA routes.
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/"
		fsrv.ServeHTTP(w, r2)
		return
	}

	fsrv.ServeHTTP(w, r)
}
