# Changelog

## Unreleased

## v0.22.0 — 2026-12-19

- `devctl sites:proxy` on a PHP site makes it a proxy site. The site keeps its domain, TLS, aliases, directory and workers. `devctl sites:proxy:rm` makes it a PHP site again; a proxy site without a directory is deleted. New endpoints `PUT` and `DELETE /api/sites/{id}/proxy`, and a new `.devctl.yaml` key `proxy` (a URL, or `upstream` and `preserve_host`).
- Workers get the PATH of the user's login shell, after `{serverRoot}/bin` and before the daemon PATH. `go`, Homebrew tools and other tools from the shell profile work without a PATH prefix in the worker command.
- Laravel Go apps (`go.mod` requires `go.laravel.com`): a new worker type `server` runs `go run . serve` with `SERVER_HOST` and `SERVER_PORT` from the site's proxy upstream. `queue` and `schedule` run `go run . queue:work` and `go run . schedule:work`. A new `.devctl.yaml` key `app_dir` sets the directory where workers run. Sites show the `laravel-go` framework, and `devctl doctor` checks that Go is installed.
- `devctl sites:tailnet <domain> [--port=443]` serves a site with HTTPS on this machine's Tailscale name, through `tailscale serve`. The app server stays on 127.0.0.1. `devctl sites:tailnet:rm` stops it. Deleting the site stops it too. The tailnet must issue HTTPS certificates.
- Fixed: on macOS, the devctl block in `AGENTS.md` and the skill used `~/ddev/sites/server/bin` when `DEVCTL_SERVER_ROOT` was not set. They now use `~/Code/sites/server/bin`.

## v0.21.0 — 2026-12-11

- `php` uses the PHP version of the site in the current directory. In a site directory or one of its subdirectories, `php artisan migrate` runs the site's version. Outside a site, `php` runs the `default_php_version` setting. When the setting is empty, `php` runs the newest installed version. `bin/php` asks the daemon which version to run. If the daemon is not running, `php` waits up to 15 seconds and then stops with an error. `php8.4` and the other versioned binaries do not change.
- New sites (create and auto-discovery) use the same default PHP version as `php`.
- The seeded `default_php_version` value `8.3` was not used by devctl. A migration clears it, so the default is the newest installed version. Set a different version with `devctl settings:set default_php_version=8.4`. The settings API rejects a value that is not a PHP version.

## v0.20.0 — 2026-12-02

- PHP 8.6 can be installed (`php-binaries-20261202.1`). PHP 8.1–8.6 now build with static-php-cli 3.0.0: 8.1.34, 8.2.36, 8.3.37, 8.4.28, 8.5.13, 8.6.0. Linux 8.x binaries need glibc 2.38 or newer (Ubuntu 24.04+, Debian 13+).
- Fixed: on macOS, PHP curl to `https://*.test` could fail TLS. libcurl used c-ares, which ignores `/etc/resolver/test`, so `*.test` resolved through the network DNS. libcurl now uses the system resolver.
- Fixed: a PHP update right after a new PHP binaries release did nothing and still printed "updated". The update now asks GitHub for the newest release first, and says when PHP is already current.
- Fixed: devctl offered a self-update as soon as a release was published, before the release build attached its binary, and the update then failed. It now offers a release only when the binary for this platform can be downloaded.
- Fixed: `devctl devctl:update` printed "Version check not yet complete" until the daily 3am check ran. It now asks GitHub at once (`POST /api/self/update/check`), and falls back to the `releases/latest` redirect when the API rate-limits. `devctl devctl:update --check` only reports a newer release.

## v0.19.1 — 2026-11-09

- Fixed: devctl did not offer a PHP update when the newest PHP binaries release rebuilt the same patch. Installs from before `php-binaries-20261109.1` (macOS builds without `xdebug.so`, static musl Linux builds) now show an update; it installs the new build and its `xdebug.so`.
- Fixed: a fresh macOS install did not say that Caddy needs `sudo devctl elevate ports`. The install output now says it, and the Caddy start error names that command.

## v0.19.0 — 2026-11-09

- Fixed: macOS MySQL install now puts `mysql`, `mysqldump`, and `mysqladmin` on PATH (same `MYSQL_HOME` wrappers as Linux). Existing installs pick this up on daemon restart.
- Fixed: macOS PostgreSQL now puts `psql` on PATH. The wrapper looked only for Percona's `psql.bin`; EDB ships `psql`.
- PATH setup now rewrites leftover `export PATH` blocks in other shell files (for example `~/.profile` from an older sites directory).
- Fixed: CLI command flags before a positional argument (`mail:list --limit=5`, `dumps:list --domain=…`) failed with "flag provided but not defined", and `--json` after a positional argument was ignored.
- Fixed: the services list showed a newly installed PHP-FPM version as not installed until the next status poll.
- Databases: **Import SQL…** and **Export database…** on the MySQL and PostgreSQL database context menu. Import streams a `.sql` or `.sql.gz` file to `mysql` / `psql` with upload progress, can create the target database, and shows engine errors in the dialog. Export downloads a full `mysqldump` / `pg_dump`.
- CLI: `db:*` commands. `db:list`, `db:create`, `db:drop` (asks first, `--force` for scripts), `db:duplicate`, `db:import` (file or stdin, `--create`), `db:export` (file or stdout), `db:query` (table or `--json`), and `db:connection` (the site database and URL from its `.env`). In a site directory, engine and name default to `DB_CONNECTION` and `DB_DATABASE`.
- The config editor now opens PostgreSQL's `postgresql.conf` and `pg_hba.conf` (two tabs). Save & Restart writes the file in `{serverRoot}/postgres/data/` and restarts PostgreSQL.
- PHP ini settings for each version. The PHP settings panel has a version selector (All versions / 8.3 / 8.4 …) and shows which values differ from all versions. `PUT /api/php/settings?version=8.4` and `devctl php:set memory_limit=1G --version=8.4` set one version. `devctl php:ini:set <all|version> <key> <value>`, `php:ini:unset`, and `php:ini:list` manage any php.ini directive. devctl writes these values in a managed block at the end of each `php.ini`, so your edits elsewhere in the file stay. Saving now restarts the running PHP-FPM pools it affects.
- Mail CLI: `mail:list` filters (`--to`, `--from`, `--subject`, `--since`), `mail:latest`, `mail:wait` (blocks until a new matching email arrives, exits 1 on timeout), `mail:links`, `mail:get --format=text|html|raw|json`, `mail:attachments`, and `mail:attachment`. `latest` works in place of a message ID.
- Added `devctl doctor` (exit 1 on failure, `--json`), `devctl doctor:fix`, and a Doctor page in the dashboard. It checks the daemon, elevate daemon, Caddy, ports 80/443, DNS, TLS trust, the PHP CA bundle, PHP-FPM pools, site PHP versions and directories, the shell PATH, service configs, updates, and disk space. Safe fixes run without root; root fixes print the `sudo devctl elevate` command.
- Security: the dashboard API now rejects write requests (POST, PUT, DELETE) that a browser sends from another origin, your own `*.test` sites included, with 403. Before, any web page could run SQL, import databases, or install and remove services through `127.0.0.1:4000`. The `/ws/dumps` and `/ws/mail` WebSockets now also refuse other origins. The CLI and `curl` are not affected.
- MCP server: `devctl mcp` (stdio) gives AI agents the devctl commands as ten tools (`sites`, `services`, `php`, `db`, `mail`, `logs`, `dumps`, `requests`, `doctor`, `settings`) with an `action` argument. The tool list is about 1.4k tokens; `action=help` gives the details on demand. Output is paged and stops at 16 KB. Destructive actions need `confirm: true`. `devctl mcp:install` prints the config for Claude Code, Cursor, OpenCode, Zed, and VS Code, and `--write` adds it.
- Dumps: devctl now captures direct Symfony `VarDumper::dump()` calls (for example Laravel `Http::dump()`), and dumps from child PHP processes such as `queue:listen` and Horizon workers. Dumps from Laravel `->dump()` / `->dd()` helpers now show your file and line, not a `vendor/` file. `dump()` now returns its argument like Symfony's. New setting **Also dump to the page** (`dump_to_page`, off by default) also prints dumps in the browser or terminal. `php_dd()` now exists as an alias of `dump()`.
- Xdebug toggle for each PHP version: the Xdebug row on a PHP-FPM settings page, `devctl php:xdebug <version> on|off [--mode=…]`, and `PUT /api/php/versions/{ver}/xdebug`. It restarts only that version's FPM pool and defaults to `xdebug.start_with_request = trigger`. `GET /api/php/versions` now reports `xdebug` (available, enabled, mode) for each version. macOS PHP binaries releases now build and ship `xdebug.so`; current installs and Linux report "not available in this PHP build".
- New site wizard. **New site** on the Sites page and `devctl sites:new <name> --template=laravel|statamic|wordpress|php` (with `--json`) create a project in the sites directory, stream the progress, and serve it at `https://<name>.test`. Laravel offers a starter kit (none, React, Vue, Svelte, Livewire), Pest or PHPUnit, and SQLite, MySQL, or PostgreSQL. WordPress gets `wp-config.php`, a MySQL database, and an admin user. devctl creates the database, writes `.env` (database, Mailpit, Valkey, `APP_URL`), and registers the site. A name that exists is refused, and a failed step removes what it created.
- Request inspector: a **Requests** page shows each PHP request, `artisan` command, and queued job with its SQL (bindings, duration, and the app file and line), dumps, logs, exceptions, jobs, cache events, outgoing HTTP calls, and views. It flags N+1 queries (same query from the same line 3 or more times), duplicate queries, slow queries, and slow requests. No app code change: the PHP prepend loads an agent that uses the `opentelemetry` extension (PHP 8.1+, Laravel; plain PDO, mysqli, and curl on 8.2+). Click a `file:line` to open your editor (`editor_url` setting). CLI: `requests:list`, `requests:show`, `requests:problems`, `requests:watch --json`; MCP tool `requests`. Settings: `inspector_enabled` (on), `inspector_n_plus_one_min`, `inspector_slow_query_ms`, `inspector_slow_request_ms`.
- Security: the dump TCP receiver now listens on `127.0.0.1` only. It listened on all interfaces, so another machine on the network could send dumps. PHP now sends dumps to the `dump_tcp_port` setting; it always used 9912.
- Node.js for each site. Each site uses the Node version from its `.nvmrc`, `.node-version`, or `package.json` `engines.node` (ranges like `>=20` and `lts/*` work). The site list and site settings show it, and site settings can change it (writes `.nvmrc`). Install and remove Node versions on the Helpers page or with `devctl node:list`, `node:install <version>`, and `node:uninstall <version>`. They use the fnm helper, which `node:install` installs when it is missing. While a version is installed, `node`, `npm`, and `npx` in `{serverRoot}/bin` pick the version for the project in the current directory.
- Share a site on a public URL. **Share** on the Sites page (or `devctl sites:share <domain>`) starts a Cloudflare quick tunnel and shows a random `https://….trycloudflare.com` URL with Copy and Stop buttons. No account is needed. `sites:unshare` and `sites:shares` stop and list shares; all take `--json`. The first share installs the new `cloudflared` helper. Tunnels stop when the daemon stops, restarts, or updates. The README "Sharing a Site" section explains what `APP_URL`, Laravel URLs, and signed URLs do over a tunnel.
- Site workers. devctl runs and supervises `queue` (`artisan queue:work`), `horizon`, `schedule` (`artisan schedule:work`), `vite` (`npm run dev` with the site's Node version), and `custom` processes for each site, with the site's PHP version. Workers restart after a crash (with a growing delay for crash loops), start again with devctl, log to the Logs page, and stop when the site is deleted. Manage them in site settings, on the site list, or with `devctl workers:*`. The dashboard sends a browser notification when a worker crashes 3 times in a row.
- Supervised services that crash again soon after a restart now wait longer before each restart (4 s up to 1 min) instead of restarting every 2 s.
- Project config file (opt-in). With the new setting **Read .devctl.yaml project files** (`project_config_enabled`, off by default), a `.devctl.yaml` in a site root sets `php`, `node` (written to `.nvmrc`), `public_dir`, `https`, `cors`, `spx`, `aliases`, `workers`, and the `services` the project needs. An uncommitted `.devctl.local.yaml` overrides it key by key. devctl applies it when it finds the site, within about 2 s of a file change, and at startup. Site settings marks the values the file controls as "Managed by .devctl.yaml" (read-only), shows file errors with their line, and lists missing or stopped required services with Install and Start buttons. devctl never installs them by itself. `devctl sites:config:init <domain>` writes the file from the current settings. A JSON Schema for editors is at `projectconfig/schema.json` and `GET /api/project-config/schema`.
- Linux PHP 8.x binaries now link glibc (and libstdc++) dynamically, so they can load Xdebug. The next PHP binaries release ships `xdebug.so` for Linux 8.0–8.5 as it does for macOS, and the Xdebug toggle works on Linux for versions installed from that release. These builds need glibc 2.38 or newer (Ubuntu 24.04+, Debian 13+). PHP 7.x stays fully static.
- Proxy sites. **Add proxy** on the Sites page (or `devctl sites:proxy <domain> <url>`, with `--json`) makes a `.test` domain with HTTPS that sends every request, WebSocket upgrades included, to a local port or URL, for example `vite.test` to `http://localhost:5173`. The upstream can be `host:port`, `http://`, or `https://`. By default the upstream gets its own `host:port` in `Host`, so Vite works without `allowedHosts`; `--preserve-host` sends the `.test` name. Edit the upstream in site settings, and delete with **Delete site** or `devctl sites:proxy:rm`. This also makes Vite HMR work from another computer (README "Vite HMR on https sites"). The service hosts (`reverb.test`, `s3.maxio.test`, …) are proxy sites too; a migration converts them.

## v0.18.1 — 2026-10-09

- Caddy now starts with `--resume` so a crash or `make install` restart loads the last Admin API config. Without that, `caddy run` came up empty (`:80`/`:443` dead) while the dashboard still reported it running. The health check now requires the `devctl` HTTP server, not a `null` `/config/`. The dashboard also restores that server when Caddy is up with empty config (macOS `make install` does not restart the elevate daemon).
- Fixed PHP HTTPS to `s3.maxio.test`: Caddy now issues internal certs for `*.s3.maxio.test` (AWS virtual-hosted bucket URLs), the PHP CA bundle includes Caddy's intermediate, FPM/CLI set `AWS_CA_BUNDLE`, and `bin/php` is a wrapper that loads php.ini plus the CA env.

## v0.18.0 — 2026-10-09

- PHP now trusts Caddy's local CA. `{serverRoot}/php/ca-bundle.crt` combines the OS CA bundle with Caddy's root so `file_get_contents`, Guzzle, Meilisearch, and S3 clients can call `https://*.test` hosts (`meilisearch.test`, `s3.maxio.test`, …) without TLS errors. `openssl.cafile` and `curl.cainfo` are set in php.ini; PHP-FPM also receives `SSL_CERT_FILE` / `CURL_CA_BUNDLE`.
- Refreshed the dashboard layout: shared nav, split views, pane primitives, and responsive pages (phone and tablet).

## v0.17.0 — 2026-10-07

- Split privileged bind into `devctl elevate daemon`. The dashboard unit has no `CAP_NET_BIND_SERVICE`. Caddy (and later FTP-style services) run under the elevate supervisor and bind `:80`/`:443` on Linux and macOS, including HTTP/3. Guest NAT no longer matches a host-wide pf `rdr`.

## v0.16.1 — 2026-10-07

- Fixed PHP-FPM reporting as stopped after a daemon restart when a leftover master still held the pool socket.

## v0.16.0 — 2026-10-06

- GitHub releases now attach platform-named binaries: `devctl-linux-x86_64` and `devctl-macos-aarch64`. Self-update downloads the asset for the current OS.
- PHP **8.0–8.5** static builds compile on macOS with the same extension set as Linux (**mysqli**, **sodium**, **spx**, **pcov**, **ffi**; **swoole** on 8.2+). macOS install uses GitHub `php-binaries-*` instead of static-php.dev. Legacy PHP **7.x** stays Linux-only.
- PHP **8.0** static builds pin ImageMagick 7.1.2-30 and imagick 3.8.1 so CI does not pull a newer unversioned pair that fails the 8.0 compile. After download, 8.0 also drops the zstd and brotli stub files (PHP 8.0 gen_stub cannot parse `const`). Failed compile jobs now upload `spc.output.log` / `spc.shell.log`.

## v0.14.0 — 2026-08-27

- Managed PostgreSQL search contrib (`pg_trgm`, `unaccent`, `fuzzystrmatch`, `btree_gin`) is wired into existing databases (`CREATE EXTENSION` on template1 and every connectable database except template0).
- Agent skill `devctl:skill` now writes exact colon command names, a first-try env guide, and a `<devctl>` block in `AGENTS.md` (same wrap pattern as Context7) so agents stop guessing DDEV / Sail / invented DB passwords.
- PHP **8.0–8.5** static builds use the custom extension set (**mysqli**, **sodium**, **pdo_mysql**, **pdo_pgsql**, **pdo_sqlite**, **spx**, **pcov**, **ffi**, **intl**, **imagick**, and the rest). PHP **8.2+** still includes **swoole**. PHP **8.0** omits protobuf, opentelemetry (current PECL needs PHP 8.1+), and **pcov** (the 8.0 PECL cfg does not compile in-tree). PHP **7.x** keeps **mysqli** and now includes **pdo_pgsql** and **pdo_sqlite** (sodium on 7.2 and 7.4; PHP 7.0 predates sodium). Reinstall or wait for a new `php-binaries-*` release to pick it up.
- Added **WP-CLI** (`wp`) to the Helpers catalog. Installing PHP still downloads it into `{serverRoot}/bin/`; you can also install, update, or uninstall it from the Helpers page or `devctl helpers:*`.

## v0.13.0 — 2026-08-20

- Hardened **git worktrees**: `vendor/` and `node_modules/` are copied (reflinked when possible) instead of symlinked so Composer `__DIR__` stays in the worktree; `.env` / `wp-config.php` / Drupal settings copies rewrite the parent hostname to the worktree vhost; lockfile mismatches skip stale dependency copies.
- Added worktree **CLI** for agents: `sites:worktree:add`, `sites:worktree:rm`, `sites:worktrees`, `sites:worktree:config`, `sites:branches` (domain, id, or path; `--json`).
- Framework detection now covers **Drupal** (composer + tarball), **Craft CMS**, **Symfony**, and WordPress **Bedrock** (`web/` public dir), with matching worktree copy/symlink defaults.
- Auto-discovered `git worktree add` checkouts inherit PHP/HTTPS/CORS from the parent and run the same seed + env-rewrite pipeline.

## v0.12.0 — 2026-08-20

- Redesigned the **dashboard UI**: grouped sidebar, dedicated pages instead of dialogs, restyled views, and shared layout primitives.
- Added **Helpers**: a services-style catalog of downloadable CLI binaries (`sqlite3`, mago, phpantom_lsp, fnm, yq) with install / update / uninstall in the dashboard and `devctl helpers:*`. sqlite3 stays default-installed; other tools are opt-in. GitHub latest-release checks and the in-memory version cache are shared with managed services.
- Replaced the **WhoDB iframe tab** with a built-in **Databases** explorer (TablePlus-style): browse MySQL, PostgreSQL, ClickHouse, and site SQLite files; inspect structure; run SQL; edit rows in place.
- Removed the **WhoDB** managed service (binary, `whodb.test` vhost, Settings connections). The Databases explorer is the only database UI. Existing installs drop leftover WhoDB files on daemon start. `/whodb` redirects to `/databases`.
- Databases explorer: per-engine **New database** button, resizable panes, export (SQL/CSV/JSON/Markdown), rename/duplicate databases and tables, editable structure, and a TablePlus-style row inspector sidebar for bulk edit/delete. Internal tables (`_timescaledb_*`, `_…`) sort last. Shift-click and Ctrl/⌘-click select ranges or individual databases, tables, and rows.

## v0.11.0 — 2026-07-23

- Fixed **pgvector portability**: Percona's bundled `vector.so` is built with `-march=native` (AVX-512) and can `SIGILL` on CPUs without AVX-512 (e.g. Zen 2 / WSL2). PostgreSQL install/update/ensure now rebuilds [pgvector](https://github.com/pgvector/pgvector) `0.8.2` with `OPTFLAGS=""` into the Percona tree.
- Fixed **ClickHouse install/update** extracting the bash-completion script named `clickhouse` instead of the real `usr/bin/clickhouse` binary (tar member selection now prefers the largest `/bin/` match). `IsInstalled` rejects non-ELF stubs so a broken install can re-download cleanly.
- Added **managed PostgreSQL extensions registry** (TimescaleDB + pgvector + pg_clickhouse) with shared install/wire steps.
- PostgreSQL install now extracts **[pg_clickhouse](https://github.com/ClickHouse/pg_clickhouse)** into the Percona tree; when ClickHouse is also installed (either order), wires `template1` with the extension, a local `clickhouse` foreign server, and a superuser mapping.
- Added `devctl postgres:extensions` and `devctl postgres:extensions:ensure` (JSON-friendly for agents).
- PostgreSQL **Settings** dialog lists managed extension status (files / wired / ready).

## v0.10.0 — 2026-07-16

- **Mostly rootless daemon with elevation**: the systemd unit now runs the daemon as the site user (`User=`) with `AmbientCapabilities=CAP_NET_BIND_SERVICE` so Caddy can bind ports 80/443 without root and without re-running elevate after Caddy updates. The daemon refuses to start as root.
- Added **`sudo devctl elevate [trust|resolver|ports|install]`** and **`sudo devctl unelevate`** for one-shot privileged OS setup (CA trust store, systemd-resolved drop-in, unit ambient caps). Day-to-day CLI stays unprivileged. `devctl elevate:status` reports configuration without sudo.
- Privileged work is performed via audited **`devctl helper <op>`** ops (euid 0, frozen argv) invoked by elevate — not by leaving the long-lived HTTP daemon as root.
- Self-update and API restart now **re-exec** the process in place (no `systemctl restart` / sudo after updates).
- DNS setup / TLS trust API handlers return `needs_elevation` with the matching elevate command when the daemon cannot write system paths.
- Install chowns the server tree to the site user after bin links/tools (and ignores broken dependency symlinks) so upgrades leave no root-owned files under `SERVER_ROOT`.

## v0.5.0 — 2026-04-07

- Added **dev tools auto-download**: the `sqlite3` CLI and `fnm` (Fast Node Manager, aliased as `nvm`) are now automatically downloaded to `{serverRoot}/bin/` (which is on `$PATH`) during `devctl install` and after each self-update. The latest version is fetched from the upstream source (sqlite.org / GitHub) and the download is skipped when the installed binary is already up-to-date. New tools can be added to `tools/tools.go` without changes to the install flow.

## v0.4.0 — 2026-04-07

- Added **auto-updater**: devctl now checks GitHub for a newer release once per day at 3 am. When an update is available, an amber upgrade button appears next to the devctl logo in the sidebar. Clicking it opens a live progress dialog, downloads and verifies the new binary, backs up the current binary, swaps it, and restarts the service via systemd. The backup is cleaned up automatically on next successful startup.
- Replaced RustFS with MaxIO — S3-compatible object storage now uses the MaxIO binary from coollabsio/maxio; vhosts renamed to maxio.test / s3.maxio.test; Laravel connection.env keys unchanged (AWS_*)
- Added **CLI** (`devctl <namespace>:<command>`): the devctl binary now doubles as a CLI that communicates with the running daemon at `127.0.0.1:4000` (or `$DEVCTL_ADDR`) without requiring root. All 30+ operations from the old MCP server are available as colon-namespaced commands: `services:list`, `services:restart <id>`, `sites:list`, `sites:php <domain> <ver>`, `logs:tail <id>`, `mail:list`, `settings:set key=val`, `php:set memory_limit=512M`, `dns:status`, `dumps:list`, `spx:profiles`, `tls:trust`, etc. Every command supports `--json` for machine-readable output.
- Added **OpenCode skill auto-generation**: run `devctl devctl:skill` to write `~/.agents/skills/devctl-cli/SKILL.md`. The daemon silently regenerates the file on each startup if it already exists.
- Added **OpenCode skill prompt during install**: `devctl install` now offers an optional "Install OpenCode skill?" prompt after the service starts (skipped with `--yes`).
- Removed **MCP server**: the `/mcp` endpoint and `mcpserver/` package have been removed. The CLI replaces all MCP tooling with no external protocol dependency.
- Fixed: `laravel` and `statamic` CLI binaries (installed via `composer global require`) are now accessible both in the user's interactive shell and in all commands devctl runs internally as the site user. devctl appends a `PATH` export block to `.bashrc`, `.zshrc`, and `.bash_profile` at install time, and prepends the Composer global bin directory (`{siteHome}/.config/composer/vendor/bin`) to `PATH` for every command it runs as the site user via `sudo`.
- Fixed: text-only emails (no HTML part) now render their plain text content in the HTML tab instead of showing "No HTML content"
- Fixed: MySQL service no longer flickers to "warning" status immediately after a restart; the health check now retries up to 6 times (3 seconds total) before reporting a restart, giving mysqld time to bring its socket up
- Fixed: auto-discovered sites are now assigned the latest installed PHP version instead of a hardcoded "8.3" default
- Fixed: manually removing a site's directory from disk now automatically deregisters it — stale sites are pruned on startup and removed in real-time via the filesystem watcher

## v0.3.0 — 2026-03-23

### RustFS — S3-compatible object storage

- Added **RustFS** as an installable managed service. devctl downloads the binary from `dl.rustfs.com`, writes a `config.env` with generated credentials, and registers two Caddy vhosts: `rustfs.test` (console proxy) and `s3.rustfs.test` (S3 API proxy on port 9000).
- RustFS runs as a supervised child process on `127.0.0.1:9000` (S3 API) and `127.0.0.1:9001` (web console). The native console is disabled; devctl's own UI is used instead.
- Data is stored at `{serverRoot}/rustfs/data`. Default credentials: `RUSTFS_ACCESS_KEY=devctl` / `RUSTFS_SECRET_KEY=devctlsecret` — edit `config.env` to customise.
- A `connection.env` is written at install time with Laravel-compatible AWS keys (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_ENDPOINT`, `AWS_USE_PATH_STYLE_ENDPOINT`, etc.) — copy these into your `.env` to use RustFS with Laravel's filesystem driver.
- New **Storage** sidebar item opens a full in-browser S3 file manager (`/rustfs`):
  - Three-panel layout: bucket list, folder tree, and object table.
  - Drag-and-drop upload with overlay; drag rows onto tree folders to move or copy (hold Ctrl to copy).
  - Recursive folder download as ZIP (assembled client-side using `fflate`).
  - Sortable columns, search/filter, breadcrumb navigation, lazy-loading folder tree.
  - Context menus on buckets and tree nodes; floating action bar for upload / new folder / download / delete.
  - Server info panel: disk usage, bucket count, object count, uptime, version.
- A server-side AWS Signature V4 proxy (`/api/rustfs/s3/` and `/api/rustfs/admin/`) signs all S3 requests so credentials never leave the server. Presigned download URLs are generated via `GET /api/rustfs/presign`.

### WhoDB — database explorer

- Added **WhoDB** (v0.100.0) as an installable managed service. devctl downloads the binary, writes a `config.env`, and registers a `whodb.test` Caddy reverse-proxy vhost.
- WhoDB runs on `127.0.0.1:8161` and is embedded in the dashboard as a full-page iframe via the new **WhoDB** sidebar link.
- devctl automatically writes pre-populated connection profiles for any installed database service: MySQL, PostgreSQL, and Valkey/Redis.
- A **hook system** (`HookRegistry`) regenerates WhoDB's `config.env` whenever another service is installed or purged, keeping connections up to date automatically.
- New **WhoDB section** in Settings: toggle `WHODB_DISABLE_CREDENTIAL_FORM`, view auto-detected connections (read-only), and manage manual connections (add / edit / delete). Changes are persisted in the SQLite database and applied immediately.

### Service updater system

- Each managed service now reports a **latest available version** by querying its upstream: GitHub Releases API for Caddy, Valkey, Meilisearch, Typesense, Mailpit, RustFS, WhoDB; Packagist for Laravel Reverb; no-op for MySQL, PostgreSQL, and DNS.
- devctl runs an **update checker once per day at 3 am**. Results are cached in memory and pushed into every `ServiceState` response as `latest_version` and `update_available`.
- The **Services page** shows an amber **"Update"** button in the action bar and a `update_available` badge on mobile cards whenever a newer version is detected. Hovering shows a tooltip with the exact from/to version.
- A **browser notification** fires once per service when an update is first detected (notification permission is requested on first visit to the Services page).
- Updates stream output in real time over SSE (same pattern as install/purge).
- Per-service update logic:
  - *Caddy, Mailpit, Typesense, Valkey, RustFS, WhoDB* — stop, replace binary, restart.
  - *Meilisearch* — dump data via API, replace binary, import dump, restart.
  - *MySQL* — re-download and extract `.deb` packages in-place, restart.
  - *PostgreSQL* — re-download and extract tarball in-place, restart.
  - *Laravel Reverb* — `composer update laravel/reverb`, restart.
  - *DNS* — no-op (built-in, nothing to update).

### Full-screen config editor

- New **config editor** for all config-enabled services (Valkey, MySQL, Meilisearch, Typesense, Mailpit, PHP-FPM). Click the file icon on any service row to open a full-screen CodeMirror 6 editor with syntax highlighting, line numbers, and Ctrl+F search.
- PHP-FPM shows two tabs — `php.ini` and `php-fpm.conf` — switchable without leaving the editor.
- **Save & Restart** button (or Ctrl+S) writes the file to disk and immediately restarts the affected service.
- INI/conf/env files use INI syntax highlighting; Meilisearch's `config.toml` uses TOML highlighting.
- The old "Config" tab in service settings dialogs has been removed in favour of the dedicated editor route (`/services/:id/config/:file`).

### Services page action bar redesign

- Per-row actions are now a joined **ButtonGroup**: Start/Stop, Restart, Update (amber, shown only when `update_available`), and a `...` overflow dropdown.
- Settings, "Edit config", and Uninstall are now inside the overflow dropdown, reducing visual noise on the default view.
- The per-row Logs button has been removed; use the new **Logs** page instead.

### SPX Profiler — speedscope flamegraph & trace parser rewrite

- Replaced the hand-rolled SVG flamegraph and Timeline tabs with an embedded [speedscope](https://github.com/jlfwong/speedscope) iframe (v1.25.0, MIT).
- The **SPX trace format changed** in recent SPX builds. The parser was completely rewritten to handle the new `[events]` / `[functions]` section format (was `# func` headers with `+/-` depth markers). JSON metadata fields were also renamed (`exec_ts`, `http_method`, `called_function_count`, etc.).
- SPX traces are converted server-side to speedscope's `SampledProfile` JSON format — stack paths are aggregated with exclusive wall-time weights. Response is gzip-compressed.
- A `maxFlameEvents = 5000` cap prevents OOM on very large traces.
- The flat-profile table was rewritten with virtual scrolling (`useVirtualList` from VueUse), sticky headers, and a row-count footer.
- Speedscope features: Time Order, Left Heavy, Sandwich views; minimap; zoom/pan; search; WebGL-accelerated rendering.
- New API endpoint: `GET /api/spx/profiles/{key}/speedscope`. New static route `/speedscope/` serves the embedded assets.
- Fixed SPX profiler list card overflowing the viewport on mobile — `overflow-hidden` and `min-w-0` applied; URL truncates with ellipsis.

### PHP-FPM `php.ini` fix

- PHP-FPM workers are now launched with `-c {dir}/php.ini`. Without this flag, FPM workers ignored the devctl-managed `php.ini`, meaning SPX profiler settings and any custom INI values were silently not applied.

### Centralised log directory + Logs page

- All managed services now write logs to `{serverRoot}/logs/<service>.log`. Previously logs were scattered across service directories or missing entirely.
- Logs rotate automatically at 10 MB with 3 backup files kept (`.log.1`, `.log.2`, `.log.3`) — no system `logrotate` dependency.
- The DNS server now has a dedicated `dns.log`; previously it had none, causing a startup error.
- New **Logs** page (`/logs`): sidebar lists all log files; clicking a file streams it live over SSE with auto-scroll and error-line highlighting. A **Clear** button truncates the selected file.

### Native config files for all services

- Valkey now starts with a full `valkey.conf` (based on the official Valkey default config) instead of CLI flags. Written once on install, user-editable.
- Meilisearch now uses a `config.toml` (based on the Meilisearch v1.37.0 default). The master key is injected from `config.env`.
- Typesense now uses a `typesense.ini` (documented INI format). The API key is injected from `config.env`.
- Mailpit is now configured via `MP_*` environment variables in `config.env` (no CLI flags). **Breaking change:** a separate `connection.env` now holds the Laravel keys (`MAIL_MAILER`, `MAIL_HOST`, `MAIL_PORT`, `MAIL_ENCRYPTION`) shown in the credentials panel — the old `config.env` was previously shown there.
- PHP `php.ini` is now seeded from the full upstream `php.ini-development` template on first install, with devctl overrides appended: dev-friendly resource limits, OPcache with `validate_timestamps=1`/`revalidate_freq=0`, SPX profiler configuration, and `auto_prepend_file`. The file is user-editable and never overwritten on restart.
- **Breaking change (Meilisearch):** `MEILI_MASTER_KEY` → `MEILISEARCH_KEY` and `MEILI_HOST` → `MEILISEARCH_HOST` in `config.env`. Update your `.env` files accordingly.
- **Breaking change (Typesense):** `config.env` now has separate `TYPESENSE_HOST`, `TYPESENSE_PORT=443`, and `TYPESENSE_PROTOCOL=https` keys (Laravel Scout format) instead of a combined URL.
- Startup migration: existing installs of Valkey, Meilisearch, or Typesense that lack a config file will have one written automatically on next devctl startup.

### MySQL plugin and ICU data fix

- Fixed MySQL startup error: `Can't open shared library component_reference_cache.so`. The installer now extracts `usr/lib/mysql/plugin/*.so` from the deb package.
- Fixed MySQL startup warning about missing ICU regex data — `icudt77l/` is now correctly extracted to `lib/mysql/private/`.
- Existing installations are automatically repaired on next devctl startup via an `EnsureMySQLPlugins` migration (idempotent no-op after first run).

### MCP server

- devctl now runs a **Model Context Protocol (MCP) server** at `/mcp` using the StreamableHTTP transport.
- Exposes **24 tools** covering all major devctl operations: site management, service control, PHP settings, DNS setup, SPX profiling, dump inspection, log access, and settings.
- Exposes **5 resources** (`devctl://sites`, `devctl://services`, `devctl://php`, `devctl://dumps`, `devctl://sites/{domain}`) and **3 prompts** (`DiagnoseSiteIssue`, `EnableProfiling`, `ServiceHealthCheck`).
- AI agents and MCP-compatible clients can now drive devctl programmatically without using the browser UI.

### Navigation changes

- Added **Logs** nav item (always visible).
- Added **WhoDB** nav item (visible when WhoDB is installed); navigating to `/whodb` while uninstalled redirects to Services.
- Added **Storage** nav item (visible when RustFS is installed); navigating to `/rustfs` while uninstalled redirects to Services.
- Root container height changed from `h-screen` to `h-dvh` (fixes mobile viewport height on browsers with dynamic toolbars).

### UI polish & bug fixes

- Dark mode completeness: all hardcoded colours in `DumpNode.vue` given `dark:` variants.
- `SitesView` mobile cards refactored to `<Card><CardContent>` with `min-w-0` + `truncate` on domain links.
- `DumpsView`, `SitesView`, and `ServicesView` header rows use `flex-wrap gap-y-2` for better mobile layout.
- `MailView` toolbar buttons standardised to `icon-xs` / `icon-sm` sizes; nested `ButtonGroup` structure flattened.
- New `--success` / `--success-foreground` CSS custom properties for consistent success-state colouring.
- New `icon-xs` (`size-7`) and `icon-sm` button size variants used consistently across toolbars.
- New shadcn-vue components: Breadcrumb, ContextMenu, DropdownMenu (used by RustFS file manager and Services action bar).
- Unknown `/api/*` paths now return 404 instead of falling through to the SPA handler.

## v0.2.1 — 2026-03-19

### SPX Profiler — custom PHP binaries

Patch release to build and publish custom PHP binaries with SPX profiler support.

## v0.2.0 — 2026-03-19

### SPX Profiler — speedscope flamegraph

- Replaced the hand-rolled SVG flamegraph and Timeline tabs with an embedded [speedscope](https://github.com/jlfwong/speedscope) iframe (v1.25.0, MIT).
- SPX traces are converted server-side to speedscope's `SampledProfile` JSON format, aggregating ~1.8M raw events into unique stack paths with exclusive wall-time weights. Response is gzip-compressed and typically a few hundred KB.
- New API endpoint: `GET /api/spx/profiles/{key}/speedscope`
- New static asset route: `/speedscope/` serves the embedded speedscope assets without SPA interference.
- Speedscope features available: Time Order, Left Heavy, Sandwich views; minimap; zoom/pan; search; WebGL-accelerated rendering.
- Fixed SPX profiler list card overflowing the viewport on mobile (375px) — added `overflow-hidden` and `min-w-0` constraints; URL now truncates with ellipsis.
- Fixed `<main>` allowing horizontal scroll on mobile (`overflow-x-hidden`).
