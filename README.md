<p align="center">
  <img src="docs/devctl-mark.png" width="64" alt="devctl logo">
</p>

# devctl

A local PHP development environment dashboard for Linux and macOS. On Linux it runs as a **non-root** systemd service. On macOS it runs as a **LaunchAgent** (`ai.devctl`). Caddy binds `:80` / `:443` from `devctl elevate daemon`. The browser UI is at `http://127.0.0.1:4000`.

devctl manages Caddy (TLS proxy), a built-in DNS server, PHP-FPM processes, and optional dev services (Valkey/Redis, PostgreSQL, MySQL, Mailpit, Meilisearch, Typesense, Laravel Reverb, MaxIO, ClickHouse) — all from a single dashboard without touching config files.

![Services page showing Caddy running and available services](docs/screenshot-services.png)

---

## Table of Contents

- [Overview](#overview)
- [Comparison](#comparison)
- [Requirements](#requirements)
- [Installation](#installation)
  - [From a release binary](#from-a-release-binary)
  - [From source](#from-source)
- [Uninstall](#uninstall)
- [Services](#services)
- [Helpers](#helpers)
- [PHP](#php)
- [DNS](#dns)
- [Sites](#sites)
- [Git Worktrees](#git-worktrees)
- [Sharing a Site](#sharing-a-site)
- [Tailnet access](#tailnet-access)
- [Workers](#workers)
- [Project config (.devctl.yaml)](#project-config-devctlyaml)
- [PHP Dumps](#php-dumps)
- [Request Inspector](#request-inspector)
- [SPX Profiler](#spx-profiler)
- [Mail](#mail)
- [Config Editor](#config-editor)
- [Logs](#logs)
- [Browser Notifications](#browser-notifications)
- [PWA (Install as an App)](#pwa-install-as-an-app)
- [CLI](#cli)
- [Ports](#ports)
- [Data Paths](#data-paths)
- [Contributing & Development](#contributing--development)
- [License](#license)

---

## Overview

devctl is a self-contained development environment manager for PHP projects on Linux and macOS. Everything runs from a single statically-linked binary that you install once and forget about:

- **No Docker**, no VMs, no `sudo` on every command.
- **One dashboard** at `http://127.0.0.1:4000` to start/stop/install services, manage PHP versions, view logs, and inspect variable dumps.
- **Automatic HTTPS** for all `*.test` sites via Caddy's internal CA — no browser warnings once you trust the certificate once.
- **Zero config files to edit** — devctl writes sensible defaults on first install. Every config file is user-editable and never overwritten on restart.
- **AI-friendly** — a CLI lets AI agents (OpenCode, Claude, Cursor) interact with your dev environment without root: `devctl services:list`, `devctl sites:list`, `devctl logs:tail caddy`, etc. `devctl mcp` serves the same commands over MCP.

All service binaries are downloaded directly from their upstream releases and stored under your sites directory (`~/ddev/sites/server/` on Linux, `~/Code/sites/server/` on macOS). Nothing is installed system-wide except the parent unit (systemd on Linux, LaunchAgent plus elevate LaunchDaemon on macOS).

---

## Comparison

How devctl compares to [Laravel Herd](https://herd.laravel.com), [Lerd](https://github.com/lerd-env/lerd), and [Yerd](https://github.com/forjedio/yerd). Competitor columns summarize their public docs and README comparison tables; features change over time — verify upstream if you need the latest.

| | Laravel Herd | Lerd | Yerd | **devctl** |
|---|---|---|---|---|
| Free | ✅ (Pro is paid) | ✅ | ✅ | ✅ |
| Open source | ❌ | ✅ | ✅ | ✅ |
| Linux | ❌ | ✅ | ✅ | ✅ |
| macOS | ✅ | ✅ | ✅ | ✅ |
| Windows | ✅ | WSL2 (beta) | ❌ | WSL2 |
| Automatic `.test` domains | ✅ | ✅ | ✅ | ✅ |
| HTTPS with a trusted local CA | ✅ | ✅ | ✅ | ✅ |
| Multiple PHP versions | ✅ | ✅ | ✅ | ✅ |
| PHP version **per site** | ✅ | ✅ | ✅ | ✅ |
| PHP runtime | PHP-FPM | PHP-FPM · FrankenPHP | PHP-FPM | PHP-FPM |
| First-class CLI | ✅ | ✅ | ✅ | ✅ |
| UI | Native app | Web app | Desktop app | Web app |
| Menu-bar / tray | ✅ | ✅ | ✅ | ❌ |
| MySQL | ✅ (Pro) | ✅ | ✅ | ✅ |
| MariaDB | ✅ (Pro) | ✅ | ✅ | ❌ |
| PostgreSQL | ✅ (Pro) | ✅ | ✅ | ✅ |
| Redis | ✅ (Pro) | ✅ | ✅ | ✅ (Valkey) |
| ClickHouse | ❌ | ✅ (container preset) | ❌ | ✅ |
| Meilisearch | ✅ (Pro) | ✅ | ✅ | ✅ |
| Typesense | ✅ (Pro) | ✅ (container preset) | ❌ | ✅ |
| Object storage (S3) | ✅ (MinIO / RustFS, Pro) | ✅ (RustFS) | ❌ | ✅ (MaxIO) |
| Mail capture | ✅ (Pro) | ✅ | ✅ | ✅ (Mailpit) |
| WebSockets (Reverb) | ✅ (Pro) | ✅ | ✅ | ✅ |
| Database GUI | ❌ | Partial (phpMyAdmin / pgAdmin presets) | ❌ | ✅ (built-in) |
| Variable dump inspector | ✅ (Pro) | ✅ | ✅ | ✅ (`dump()` / `dd()`) |
| Full query / N+1 inspector | ✅ (Pro) | ✅ | ✅ | ✅ (PHP 8.1+) |
| SPX profiler | ✅ (macOS) | ✅ | ❌ | ✅ |
| Git worktrees | ✅ (Workspaces) | ✅ | ❌ | ✅ |
| Share a site publicly | ✅ | ✅ | ✅ | ✅ |
| Proxy a `.test` domain to a local port | ✅ (`herd proxy`) | ✅ | ✅ | ✅ |
| Health checks (`doctor`) | ❌ | ✅ | ✅ | ✅ |
| AI integration | MCP | MCP | MCP | CLI + skill + MCP |
| Per-project Node isolation | ❌ | ✅ | tools install | ✅ (fnm) |
| Rootless day-to-day | ✅ | ✅ | ✅ | ✅ |
| Containers / VM | None | Podman | None | None [^no-containers] |

[^no-containers]: No Docker/Podman by design — managed services are native binaries, not container images.

**Related comparisons (upstream):** [Yerd vs Herd vs Lerd](https://github.com/forjedio/yerd#yerd-vs-herd-vs-lerd) · [Why Lerd](https://github.com/lerd-env/lerd#why-lerd)

---

## Requirements

- **OS**: Ubuntu 24.04+ or Debian 13+ (amd64 or arm64, also under WSL2 on Windows), or macOS 15+ (Apple silicon)
- **sudo once** for elevation (CA trust, DNS resolver, privileged ports). Day-to-day work does **not** need root. On Linux, `devctl install` also needs sudo. On macOS, install and uninstall run as the site user.
- A non-root user whose sites directory devctl will manage (`~/ddev/sites` on Linux, `~/Code/sites` on macOS)
- **DNS**: the `.test` TLD must resolve to your machine. The easiest approach is `sudo devctl elevate resolver` (see [Elevation](#elevation) and [DNS](#dns)). Alternatively, configure a wildcard `*.test` entry in your router's DNS.
- **No Homebrew.** Service binaries come from vendor downloads only.

---

## Installation

### From a release binary

Download the latest binary from the [Releases](https://github.com/godismyjudge95/devctl/releases) page, then run the interactive installer. Linux uses `devctl-linux-x86_64`. macOS (Apple silicon) uses `devctl-macos-aarch64`.

**Linux:**

```sh
chmod +x devctl-linux-x86_64
sudo ./devctl-linux-x86_64 install
```

**macOS:**

```sh
chmod +x devctl-macos-aarch64
./devctl-macos-aarch64 install
```

If macOS blocks the download (`com.apple.quarantine`), clear the attribute first:

```sh
xattr -d com.apple.quarantine ./devctl-macos-aarch64
```

Do not run the macOS installer as root. It writes `~/Library/LaunchAgents/ai.devctl.plist` and loads it with `launchctl`.

The installer prompts you to confirm:

1. Which user's sites directory devctl should manage (auto-detected from `SUDO_USER` on Linux, or the current user on macOS)
2. Where your sites are stored (default: `~/ddev/sites` on Linux, `~/Code/sites` on macOS)
3. Where to install the devctl binary (default: `{sites-dir}/server/devctl/devctl`)

On Linux it then writes the systemd unit, enables the service, and confirms it is running. On macOS it writes the LaunchAgent and waits for `http://127.0.0.1:4000`.

For non-interactive (scripted) installs, pass all flags explicitly:

```sh
# Linux
sudo ./devctl install --user alice --sites-dir /home/alice/sites --yes

# macOS
./devctl install --user alice --sites-dir /Users/alice/sites --yes
```

| Flag | Description |
|---|---|
| `--user` | Non-root user whose sites dir devctl will manage. Auto-detected from `SUDO_USER` on Linux, or the current user on macOS. |
| `--sites-dir` | Directory where sites are stored. Default: `~/ddev/sites` on Linux, `~/Code/sites` on macOS. |
| `--path` | Directory to install the devctl binary into. Default: `{sites-dir}/server/devctl`. |
| `--yes` | Skip all confirmation prompts. On Linux, requires `--user` when `SUDO_USER` is unset. |

The dashboard will be available at **http://127.0.0.1:4000** once the service starts.

### From source

Requirements: Go 1.25+, Node.js 18+, npm.

```sh
git clone https://github.com/godismyjudge95/devctl
cd devctl
make build
make install
```

`make build` / `make install` run `npm ci` in `frontend/` when `vue-tsc` is missing (a fresh clone has no `node_modules/`).

Never run `sudo make install`. The Makefile builds as your user. Linux recipes call sudo only for the unit and binary copy. macOS recipes do not use sudo.

On Linux, `make install` copies the binary to `{serverRoot}/devctl/devctl` and writes `devctl.service` plus `devctl-elevate.service`. On macOS it writes `~/Library/LaunchAgents/ai.devctl.plist`; `sudo devctl elevate ports` writes `/Library/LaunchDaemons/ai.devctl.elevate.plist`. Edit `HOME`, `DEVCTL_SITE_USER`, and `DEVCTL_SERVER_ROOT` in the generated unit if you need non-default paths.

---

## Auto-update

devctl checks GitHub for a newer release once per day at 3 am.

When a newer version is available an amber **↑** button appears next to the **devctl** logo in the sidebar. Hovering over it shows a tooltip with the target version (e.g. *Update devctl to v0.4.0*). Clicking the button opens a progress dialog that streams the download and install steps live, then automatically restarts the service.

**How it works:**

1. The OS-specific binary is downloaded from the GitHub release (`devctl-linux-x86_64` on Linux, `devctl-macos-aarch64` on macOS) and verified by running `--version`.
2. The running binary is backed up as `devctl.bak` next to the installed binary.
3. The new binary replaces the current one atomically.
4. Linux: `systemctl restart devctl`. macOS: LaunchAgent `KeepAlive` restarts the process.
5. On the next clean startup, the `devctl.bak` backup is removed automatically.

If the download or verification step fails the current binary is not replaced and an error is shown in the dialog.

---

## Uninstall

**Linux:**

```sh
sudo devctl uninstall
```

**macOS:**

```sh
devctl uninstall
```

Stops the parent daemon, removes the systemd unit or LaunchAgent plist, and optionally removes the binary and devctl data directory (`{serverRoot}/devctl/`). Your sites directory is never touched.

To also remove all installed service binaries in one step, use `--purge-services`:

```sh
sudo devctl uninstall --purge-services
```

Or combine with `--yes` to skip all confirmation prompts:

```sh
sudo devctl uninstall --yes --purge-services
```

---

## Services

Manage all services from the **Services** tab of the dashboard. Caddy and the DNS server are always-on. All other services are optional and can be installed on demand with one click.

Each installed service can be started, stopped, and restarted from the dashboard. Expand any service row to view connection credentials and the config file path.

### Update checker

devctl checks for newer versions once per day at 3 am. When an update is available, an amber **"update"** badge appears next to the version string and an **Update** button is shown. Hovering shows the exact from/to version. Updates stream their output live via SSE.

| Service | Port(s) | `.test` vhost | Download source | Config file |
|---|---|---|---|---|
| Caddy | `:80`, `:443`, `127.0.0.1:2019` (admin) | — | [github.com/caddyserver/caddy](https://github.com/caddyserver/caddy/releases) | `{serverRoot}/caddy/Caddyfile` (auto-managed) |
| DNS Server | `127.0.0.1:5354` (UDP+TCP) | — | Embedded goroutine (no download) | — |
| Valkey (Redis-compatible) | `127.0.0.1:6379` | — | Linux: [download.valkey.io](https://download.valkey.io/releases/). macOS: [Herd Valkey zip](https://download.herdphp.com/services/valkey/8.1.10-universal.zip) (valkey.io has no Darwin artifact). | `{serverRoot}/valkey/valkey.conf` |
| PostgreSQL + extensions | `127.0.0.1:5432` | — | Linux: [Percona PG tarball](https://downloads.percona.com/downloads/postgresql-distribution-18/). macOS: [EDB PostgreSQL zip](https://www.enterprisedb.com/download-postgresql-binaries). TimescaleDB, pgvector, and pg_clickhouse come prebuilt from a devctl `pg-extensions-*` release. Nothing compiles on your machine. | `{serverRoot}/postgres/data/postgresql.conf` |
| MySQL | `127.0.0.1:3306` | — | Linux: [repo.mysql.com/apt](https://repo.mysql.com/apt/) (Ubuntu `.deb` packages, extracted in-place). macOS: [official macos15-arm64 tarball](https://dev.mysql.com/downloads/mysql/). | `{serverRoot}/mysql/my.cnf` |
| Meilisearch | `127.0.0.1:7700` | `meilisearch.test` | [github.com/meilisearch/meilisearch](https://github.com/meilisearch/meilisearch/releases) | `{serverRoot}/meilisearch/config.toml` |
| Typesense | `127.0.0.1:8108` | `typesense.test` | [dl.typesense.org](https://dl.typesense.org/releases/) | `{serverRoot}/typesense/typesense.ini` |
| Mailpit | `127.0.0.1:8025` (web), `127.0.0.1:1025` (SMTP) | — | [github.com/axllent/mailpit](https://github.com/axllent/mailpit/releases) | `{serverRoot}/mailpit/config.env` (env vars) |
| Laravel Reverb | `127.0.0.1:7383` | `reverb.test` | [packagist.org/laravel/reverb](https://packagist.org/packages/laravel/reverb) (via Composer) | `{serverRoot}/reverb/.env` |
| MaxIO | `127.0.0.1:9900` (S3 API) | `maxio.test`, `s3.maxio.test` | [github.com/coollabsio/maxio](https://github.com/coollabsio/maxio/releases) (always latest) | `{serverRoot}/maxio/config.env` |
| ClickHouse | `127.0.0.1:8123` (HTTP), `127.0.0.1:9000` (native TCP) | — | Linux: [packages.clickhouse.com/tgz](https://packages.clickhouse.com/tgz/stable/). macOS: [builds.clickhouse.com](https://builds.clickhouse.com/master/macos-aarch64/clickhouse). | `{serverRoot}/clickhouse/config.xml` |
| PHP-FPM (per version) | Unix socket | — | GitHub `php-binaries-*` (`linux-x86_64` and `macos-aarch64` for PHP 8.0–8.6; legacy 7.x is linux-only) | `{serverRoot}/php/{version}/php.ini` |

**Notes:**

- Supervised services (Valkey, MySQL, Meilisearch, Typesense, Mailpit, Reverb, MaxIO, ClickHouse, PHP-FPM) run as direct child processes of the parent daemon. There is no per-service systemd unit or Homebrew formula.
- PostgreSQL and ClickHouse run as supervised child processes but drop privileges to `DEVCTL_SITE_USER` on Linux (both refuse to start as root against non-root data).
- PostgreSQL manages extensions via a small registry: [TimescaleDB Community Edition](https://github.com/timescale/timescaledb), [pgvector](https://github.com/pgvector/pgvector) (built with `OPTFLAGS=""`, which replaces Percona's `-march=native` AVX-512 binary with a portable build), and [pg_clickhouse](https://github.com/ClickHouse/pg_clickhouse). GitHub Actions (`build-pg-extensions.yml`) builds all three against the exact PostgreSQL build devctl installs and publishes them as a `pg-extensions-*` release. devctl downloads that file and unpacks it into the PostgreSQL tree. You do not need a compiler, cmake, git, or the Xcode Command Line Tools. Stock contrib search modules already in the tree (`pg_trgm`, `unaccent`, `fuzzystrmatch`, `btree_gin`) are wired with `CREATE EXTENSION` on **`template1`** and every connectable database except `template0`. Timescale sets `shared_preload_libraries` and runs `CREATE EXTENSION` on the default `postgres` database. When ClickHouse is also installed (either install order), `pg_clickhouse` is wired into **`template1`** only (`CREATE EXTENSION` + foreign server `clickhouse` + user mapping for the superuser), so new databases inherit the FDW. Status: Services → PostgreSQL → Settings, or `devctl postgres:extensions`.
- Valkey's service ID is `redis` for Laravel `.env` compatibility (`REDIS_HOST`, `REDIS_PORT`, etc.).
- Config files are written once on install and never overwritten on restart. User edits are preserved.
- Mailpit is configured via `MP_*` environment variables in `config.env` rather than a native config file.
- Meilisearch updates are handled autonomously: devctl dumps the index data, replaces the binary, then re-imports the dump automatically.
- Reverb exposes a Laravel-ready credentials block in the Services view: `REVERB_APP_ID=1001`, `REVERB_APP_KEY=DEVCTL`, `REVERB_APP_SECRET=DEVCTL`, `REVERB_HOST=reverb.test`, `REVERB_PORT=443`, `REVERB_SCHEME=https`.
- ClickHouse is installed as a single multi-call binary (no APT/Docker). CLI tools (`clickhouse-client`, `clickhouse-local`, …) are symlinked into `{serverRoot}/bin`. It uses the upstream default ports (`8123` HTTP, `9000` native TCP). The process runs as `DEVCTL_SITE_USER` because ClickHouse refuses to start as root against a non-root data directory.

### Databases

![Databases explorer](docs/screenshot-databases.png)

The **Databases** sidebar opens a built-in explorer (not an iframe) for every local engine that is installed and running:

- **MySQL** and **PostgreSQL** — full catalog/table browser, inline cell edit, insert/delete rows, create/drop databases and tables
- **ClickHouse** — browse databases/tables and run SQL (row-level edits are not supported)
- **SQLite** — auto-discovers Laravel-style `{site}/database/database.sqlite` files under the sites directory

The layout follows TablePlus: engines and databases on the left, tables in the middle, and a Data / Structure / Query pane on the right. Shift-click selects a range and Ctrl/⌘-click toggles individual databases, tables, or rows. Double-click a cell to edit (when the table has a primary key). The query editor runs SQL against the selected database; Ctrl/⌘+Enter executes.

Right-click a MySQL or PostgreSQL database for **Import SQL…** and **Export database…**. Import takes a `.sql` or `.sql.gz` file, can create the target database, and streams it to `mysql` / `psql` without loading it into memory. Export downloads a full `mysqldump` / `pg_dump`. Engine errors show in the import dialog. The API is `POST /api/databases/{engine}/databases/{name}/import[?create=1]` (raw dump as the request body) and `GET /api/databases/{engine}/databases/{name}/export`.

### MaxIO

![MaxIO file browser showing bucket contents](docs/screenshot-maxio.png)

[MaxIO](https://github.com/coollabsio/maxio) is a high-performance S3-compatible object storage server (single binary from coollabsio/maxio). Install it from the Services tab. Default credentials are `devctl` / `devctlsecret` — edit `{serverRoot}/maxio/config.env` to change them. Data is stored at `{serverRoot}/maxio/data`. The S3 API listens on loopback port `9900` and is reached via the `s3.maxio.test` / `maxio.test` Caddy vhosts (and the dashboard Storage UI). Caddy also serves `*.s3.maxio.test` so the AWS SDK's default virtual-hosted style (`https://{bucket}.s3.maxio.test`) gets a matching TLS certificate. Browser uploads (e.g. Livewire direct-to-S3) work cross-origin because Caddy injects CORS headers on `s3.maxio.test` (and every new bucket also gets a permissive S3 CORS policy).

For Laravel, copy the generated `connection.env` values into your `.env`:

```env
AWS_ACCESS_KEY_ID=DEVCTL
AWS_SECRET_ACCESS_KEY=DEVCTL
AWS_DEFAULT_REGION=us-east-1
AWS_ENDPOINT=https://s3.maxio.test
AWS_USE_PATH_STYLE_ENDPOINT=true
```

---

## Helpers

Helpers are optional CLI binaries downloaded into `{serverRoot}/bin/` (on `PATH`). They are not supervised services — no start/stop, just install / update / uninstall.

![Helpers catalog](docs/screenshot-helpers.png)

sqlite3 is installed by default. Everything else is opt-in from the **Helpers** page or the CLI.

| Helper | Source | Notes |
|---|---|---|
| `sqlite3` | [sqlite.org](https://www.sqlite.org/download.html) | Default. Cannot be uninstalled. |
| `mago` | [carthage-software/mago](https://github.com/carthage-software/mago) | PHP linter / formatter / analyzer |
| `phpantom_lsp` | [PHPantom-dev/phpantom_lsp](https://github.com/PHPantom-dev/phpantom_lsp) | PHP language server |
| `wp` | [wp-cli/wp-cli](https://github.com/wp-cli/wp-cli) | WordPress CLI (`wp`). Also installed when you install PHP. |
| `fnm` | [Schniz/fnm](https://github.com/Schniz/fnm) | Fast Node Manager, also linked as `nvm` |
| `yq` | [mikefarah/yq](https://github.com/mikefarah/yq) | YAML / JSON / XML processor |
| `cloudflared` | [cloudflare/cloudflared](https://github.com/cloudflare/cloudflared) | Cloudflare Tunnel client. Installed on the first [share](#sharing-a-site). |

devctl checks GitHub (or sqlite.org) daily for newer releases, the same way it does for managed services. An update badge appears in the dashboard when a newer version is available.

```sh
devctl helpers:list
devctl helpers:available
devctl helpers:install mago
devctl helpers:update mago
devctl helpers:uninstall mago
```

### Node.js for each site

devctl installs Node.js versions with fnm into `{serverRoot}/node`. Install, list, and remove them on the **Helpers** page or with `devctl node:*`. `node:install` installs fnm first when it is missing.

Each site uses the Node version its own files ask for. devctl reads `.nvmrc`, then `.node-version`, then `package.json` `engines.node`, in the site directory or the nearest parent that has one. Exact versions (`20.11.1`), majors (`22`), `lts/*`, `lts/<name>`, and ranges (`>=20`, `^18.17`) all work. Without a version file a site uses the newest installed LTS. There is no database setting: the file in the project is the source of truth.

The site list and site settings show each site's Node version. Changing it in site settings writes `.nvmrc`.

While a Node version is installed, `{serverRoot}/bin/node`, `npm`, and `npx` are shims. They pick the version for the project in the current directory and run it with `fnm exec`. When the last version is removed, the shims go away and a system Node on `PATH` works again.

```sh
devctl node:install 22
devctl node:install lts
devctl node:list
devctl node:uninstall v20.11.1
```

---

## PHP

PHP versions are installed as self-contained binaries (no PPA, no system PHP packages). Supported minors: **7.0, 7.2, 7.4, 8.0, 8.1, 8.2, 8.3, 8.4, 8.5, 8.6**. PHP **8.1–8.6** are compiled with [static-php-cli](https://github.com/crazywhalecc/static-php-cli) v3 using the custom extension set: **mysqli**, **sodium**, **pdo_mysql**, **pdo_pgsql**, **pdo_sqlite**, **ffi**, **intl**, **imagick**, **spx**, **pcov**, and the rest of the previous static build (8.2–8.5 also include **swoole**, which does not support PHP 8.6 yet). PHP **8.0** (8.0.30, the last 8.0 release) keeps the binaries of the last static-php-cli v2 build; it omits protobuf, opentelemetry, and **pcov**. PHP **7.x** is a smaller set that still includes **mysqli**, **pdo_mysql**, **pdo_pgsql**, and **pdo_sqlite** (sodium on 7.2 and 7.4; PHP 7.0 predates sodium).

On Linux, PHP 8.x links glibc and libstdc++ from the system and everything else statically, so it can load `xdebug.so`. The binaries are built on Ubuntu 24.04 and need glibc 2.38 or newer: Ubuntu 24.04 or newer, or Debian 13 or newer. PHP 7.x on Linux is fully static (musl) and runs on any distribution. devctl starts each downloaded PHP before it replaces the installed one. On an older system the install stops with a glibc message and the installed PHP stays. macOS binaries need macOS on Apple silicon.

devctl resolves PHP downloads from the newest immutable `php-binaries-*` release and reads `php-binaries.json` metadata from that release to surface patch-level updates such as `8.4.18 -> 8.4.19` in the Services UI.

Install any available version from the Services tab. Each version runs as:

```
{serverRoot}/php/{version}/php-fpm -c {serverRoot}/php/{version}/php.ini \
  --nodaemonize --fpm-config {serverRoot}/php/{version}/php-fpm.conf
```

`php-fpm.conf` sets `daemonize = no` and a pid file. On start, leftover FPM masters for that version are stopped so a stale socket cannot block a new pool.

### php.ini defaults

On first install, devctl creates a `php.ini` based on the full upstream `php.ini-development` template with the following overrides appended:

| Setting | Default |
|---|---|
| `memory_limit` | `256M` |
| `upload_max_filesize` | `128M` |
| `post_max_size` | `128M` |
| `max_execution_time` | `120` |
| OPcache | Enabled with `validate_timestamps=1`, `revalidate_freq=0` (dev-safe) |
| SPX profiler | Pre-configured (zero overhead when not active) |
| `auto_prepend_file` | Points to `{serverRoot}/devctl/prepend.php` (for dumps) |
| `openssl.cafile` / `curl.cainfo` | `{serverRoot}/php/ca-bundle.crt` (OS CAs + Caddy local CA) |

The `php.ini` is user-editable and never overwritten on restart. To regenerate it with updated defaults, delete the file and restart devctl.

The **PHP settings** panel in the dashboard edits `memory_limit`, `upload_max_filesize`, `post_max_size`, and `max_execution_time`. Its version selector chooses **All versions** or one version (8.3, 8.4, …). A version value wins over the all-versions value, and the panel marks each value that differs from all versions. Saving restarts the running PHP-FPM pools it affects.

Any other php.ini directive can be set from the CLI with `devctl php:ini:set <all|version> <key> <value>`. devctl stores these values in its database and writes them in a managed block at the end of each `php.ini` (last assignment wins). Edits elsewhere in `php.ini` stay. Do not edit inside the block, because devctl rewrites it.

**Xdebug** is turned on and off for one PHP version at a time: the Xdebug row on a PHP-FPM settings page, or `devctl php:xdebug 8.4 on|off [--mode=debug,develop]`. Only that version's FPM pool restarts. devctl writes `zend_extension`, `xdebug.mode` (default `debug`), and `xdebug.start_with_request = trigger` into the managed block, so a debug session starts only when the browser extension sets the `XDEBUG_SESSION` cookie. Off removes the extension, so normal requests pay nothing. Other `xdebug.*` directives you set with `php:ini:set` stay. Xdebug needs a PHP build that ships `xdebug.so`: PHP 8.x from `php-binaries-20261109.1` or newer, on macOS and Linux. PHP 7.x, and versions installed from an older release, report "not available in this PHP build" until that version is installed again.

### Config editor

Click the file icon on any PHP-FPM row in the Services tab to open the full-screen config editor. PHP-FPM shows two tabs — `php.ini` and `php-fpm.conf` — switchable without leaving the editor.

### CLI wrappers

On each PHP version install, devctl creates:

- `{serverRoot}/bin/php{version}` — version-specific CLI wrapper (e.g. `php8.4`)
- `{serverRoot}/bin/php` — runs the PHP version of the site that contains the current directory. Outside a site, or in a site with no PHP version, it runs the `default_php_version` setting, or the newest installed version when the setting is empty. It asks the devctl daemon which version to run, so the daemon must be running. New sites with no PHP version get the same default. Change it with `devctl settings:set default_php_version=8.4`.

The wrappers load that version's `php.ini` and set `SSL_CERT_FILE`, `CURL_CA_BUNDLE`, and `AWS_CA_BUNDLE` so Artisan and the AWS SDK trust `https://*.test`.

MySQL install writes `{serverRoot}/bin/mysql`, `mysqldump`, and `mysqladmin` wrappers with `MYSQL_HOME` set so they read `{serverRoot}/mysql/my.cnf`. PostgreSQL writes `{serverRoot}/bin/psql`, `pg_dump`, `pg_restore`, `createdb`, and `dropdb` (the `psql` wrapper uses `psql.bin` on Linux and `psql` on macOS). Existing installs receive these wrappers on daemon restart.

### Global Composer tools

devctl sets the site user's global Composer `bin-dir` to `{serverRoot}/bin`, which is already on PATH. So every tool from `composer global require` runs by name in a new terminal, with no extra PATH entry. When PHP is installed, devctl also runs `composer global require laravel/installer`, so `laravel` is there too. On daemon start, an older install moves its global tools into `{serverRoot}/bin` with `composer global install`. Composer does not replace a file that is already there (for example `php` or `composer`), so a global tool can not hide a devctl tool. devctl does not install `statamic/cli`, because its dependencies conflict with the current Laravel installer in the same global Composer project.

devctl adds `{serverRoot}/bin` to the site user's interactive shell PATH by appending an `export PATH=...` block to `.zshenv` (zsh) or `.bashrc` / `.bash_profile` / `.profile` (bash). A later install also rewrites leftover PATH blocks in other shell files, so an older sites directory in `~/.profile` is replaced. This means `laravel new` and other global Composer tools are available immediately in a new terminal.

**Helpers in `{serverRoot}/bin/`:** sqlite3 is downloaded on install (and kept up to date). Other CLI helpers (mago, phpantom_lsp, wp, fnm, yq) are opt-in — see [Helpers](#helpers). Already-installed helpers are updated after a self-update. Installing a PHP version also downloads WP-CLI (`wp`) into this directory.

---

## DNS

devctl includes a built-in DNS server that runs as an in-process goroutine (no separate binary, no daemon). It intercepts queries for configurable TLDs and returns a fixed A record, forwarding all other queries upstream.

**Default behaviour:**

- Listens on `127.0.0.1:5354` (UDP and TCP)
- Intercepts `*.test` queries. When Target IP is empty, a query from loopback returns `127.0.0.1` (so a browser on this machine can use port 443). A query from another host returns the current LAN IP (re-detected on every query).
- Forwards all other queries to the system upstream resolver (read from `/run/systemd/resolve/resolv.conf`, falling back to `/etc/resolv.conf`, then `8.8.8.8`)

### Configuring via the dashboard

Open the gear icon on the DNS Server row in the Services tab:

| Setting | Description |
|---|---|
| Port | UDP/TCP port the server listens on (default `5354`) |
| TLD(s) | Comma-separated list of TLDs to intercept (default `.test`) |
| Target IP | IP address returned for intercepted queries. Leave empty for split answers (`127.0.0.1` to this machine, LAN IP to other hosts; DHCP-safe). Click **Auto-detect** to pin the current LAN IP. |
| System DNS | One-click integration with `systemd-resolved` to route `.test` queries system-wide |

### systemd-resolved integration

Writing the resolver drop-in requires root. Prefer the typed elevate command:

```sh
sudo devctl elevate resolver
```

This writes `/etc/systemd/resolved.conf.d/99-devctl-dns.conf` and reloads `systemd-resolved`, routing all `.test` queries to devctl's DNS server — no router config or `/etc/hosts` entries needed.

The generated drop-in:

```ini
[Resolve]
DNS=127.0.0.1:5354
Domains=~test
```

Reverse with `sudo devctl unelevate resolver`.

### macOS resolver

On macOS, `sudo devctl elevate resolver` writes `/etc/resolver/<tld>` so `*.test` queries go to `127.0.0.1:5354`. Empty Target IP answers `127.0.0.1` to this Mac so Chrome uses loopback. Caddy listens on `:80` and `:443` from `devctl elevate daemon`. Reverse the resolver with `sudo devctl unelevate resolver`.

---

## Sites

devctl auto-discovers PHP projects in your configured sites watch directory (default `~/ddev/sites` on Linux, `~/Code/sites` on macOS) and creates `*.test` vhosts with automatic HTTPS via Caddy's internal CA. Newly discovered sites are automatically assigned the latest installed PHP version.

When a site directory is removed from disk, devctl automatically deregisters it — both at startup (stale entries are pruned on boot) and at runtime (the filesystem watcher detects deletions and removes the site immediately).

![Sites page](docs/screenshot-sites.png)

**Per-site controls:**

- Assign a PHP version (each site can run a different version)
- Enable or disable the SPX profiler
- Toggle HTTPS
- Toggle CORS header injection (disable when the app manages its own CORS, e.g. Laravel embed routes). Service reverse-proxy hosts (`s3.maxio.test`, `meilisearch.test`, `reverb.test`, …) always enable CORS so browser clients on other `*.test` origins can call them.
- Set a custom public directory

**TLS:** Caddy's internal CA generates certificates automatically. To eliminate browser warnings, trust the CA with:

```sh
sudo devctl elevate trust
```

(Requires the daemon + Caddy to be running so the CA can be read.)

PHP does not use the OS trust store (the static OpenSSL build looks at `openssl.cafile` / `curl.cainfo`). On startup — and after Caddy starts — devctl writes `{serverRoot}/php/ca-bundle.crt` (OS CAs plus Caddy's local root and intermediate) and points every PHP version at it. `{serverRoot}/bin/php` is a wrapper that loads that php.ini and sets `SSL_CERT_FILE`, `CURL_CA_BUNDLE`, and `AWS_CA_BUNDLE`. That is what lets `file_get_contents`, Guzzle, Meilisearch, and the AWS SDK call `https://meilisearch.test`, `https://s3.maxio.test`, and other `*.test` hosts without TLS errors. PHP-FPM gets the same environment variables. You do not need `elevate trust` for PHP; that command is for browsers.

**Framework detection:** devctl inspects `composer.json` and common project files to detect Laravel, Statamic, WordPress (classic and Bedrock), Drupal, Craft CMS, Symfony, and generic PHP projects.

### New site wizard

**New site** on the Sites page (or `devctl sites:new`) creates a project in the sites directory and serves it at `https://<name>.test` in one step. Progress streams to the page or the terminal.

![New site wizard](docs/screenshot-new-project.png)

| Template | Options | What runs |
|---|---|---|
| Laravel | Starter kit (none, React, Vue, Svelte, Livewire), Pest or PHPUnit, SQLite, MySQL, or PostgreSQL | `laravel new` (with `npm` for a starter kit), then `artisan migrate` for MySQL and PostgreSQL |
| Statamic | | `composer create-project statamic/statamic` |
| WordPress | Admin user, password, and email | `wp core download`, `wp config create`, `wp core install` |
| Plain PHP | | Writes an `index.php` |

The Laravel installer is the one devctl installs with PHP. The installers run as the site user through the devctl `php` wrapper. For MySQL and PostgreSQL, devctl creates a database named after the project (hyphens become underscores). The `.env` gets `APP_URL=https://<name>.test`, the database credentials from the service, Mailpit for mail, and Valkey for Redis (when those services are installed). WordPress keeps its settings in `wp-config.php`.

devctl refuses a name when the directory, the site, or the database already exists. If a step fails, devctl removes the site, the directory, and the database it created. Closing the page or pressing Ctrl+C does not stop a creation that has started.

```sh
devctl sites:new hello --template=php
devctl sites:new shop --template=laravel --starter-kit=react --database=mysql
devctl sites:new blog --template=wordpress --admin-user=daniel --json
```

### Proxy sites

A proxy site is a `.test` domain that sends every request to a dev server on a local port or URL. Caddy gives it HTTPS like any other site. WebSocket upgrades pass through, so Vite HMR works. A new proxy site has no root directory and no PHP.

Create one with **Add proxy** on the Sites page, or with the CLI:

```sh
devctl sites:proxy vite.test http://localhost:5173
devctl sites:proxy myapi.test 127.0.0.1:3000 --preserve-host
devctl sites:proxy:rm vite.test
```

Run `sites:proxy` again with a new URL to change the upstream, or change it in site settings.

**A PHP site becomes a proxy site.** Run `sites:proxy` with the domain of an existing PHP site (for example a site that devctl found in the sites directory) to send its requests to an app server instead of PHP-FPM. The site keeps its domain, aliases, TLS, project directory, and workers. `sites:proxy:rm` on such a site makes it a PHP site again; on a proxy site with no directory it deletes the site. A `proxy` key in [`.devctl.yaml`](#project-config-devctlyaml) does the same as `sites:proxy`.

```sh
devctl sites:proxy myapp.test http://localhost:8200   # the PHP site myapp.test now proxies to port 8200
devctl sites:proxy:rm myapp.test                      # PHP again
```

- **Upstream.** `host:port` (plain http), `http://host:port`, or `https://host:port`. No path. Caddy does not verify the certificate of an https upstream on `localhost` or a loopback IP, because dev servers use self-signed certificates. It verifies all other https upstreams.
- **Host header.** By default the upstream gets its own `host:port` in `Host` (for example `localhost:5173`). Dev servers that check `Host`, such as Vite (`server.allowedHosts`), accept this with their default config. `X-Forwarded-Host` has the `.test` name and `X-Forwarded-Proto` is `https`. Turn on **Preserve Host header** (`--preserve-host`) when the app must see the `.test` name in `Host`. Vite then needs `server.allowedHosts: ['vite.test']`.
- **Sharing.** `devctl sites:share` works for proxy sites.
- **Not available.** Workers, worktrees, `.devctl.yaml`, and Node pinning need a project directory. A proxy site made from a PHP site has one; a new proxy site does not. SPX needs PHP.

---

## Git Worktrees

Any git-backed site can have worktrees added from the dashboard or the CLI. Pick or create a branch, optionally configure which paths to copy or symlink from the parent, and create the worktree.

The worktree is created as a sibling directory (`~/sites/myapp-feature-x/`) and immediately gets its own Caddy vhost. Open it like any other site: visit `https://myapp-feature-x.test`, or click the domain on the worktree card.

**Domain naming:** `{parent-dir}-{branch-slug}.test`. Branch slugging: lowercase; `/`, `_`, `.`, and other non-alphanumerics become `-`; `origin/` is stripped (`origin/my-branch` → `myapp-my-branch.test`). Example: parent dir `myapp`, branch `feature/auth` → `https://myapp-feature-auth.test`.

**Shared resources:** `vendor/` and `node_modules/` are **copied** (reflinked when the filesystem supports it), never symlinked. PHP resolves `__DIR__` through symlinks, so a symlinked `vendor/` makes Composer load classes from the parent checkout. If `composer.lock` (or the JS lockfile) differs from the parent, that directory is skipped so you can `composer install` / `npm install` for the branch.

`.env` (or `.env.example`) is copied and the parent hostname is rewritten to the worktree vhost (`APP_URL`, `SESSION_DOMAIN`, `SANCTUM_STATEFUL_DOMAINS`, WordPress `WP_HOME` / `WP_SITEURL`, Drupal `$base_url`, …). `DB_DATABASE` is left pointing at the parent database so worktrees share data by default.

| Project type | Copied from parent | Symlinked from parent |
|---|---|---|
| Laravel / Statamic / Symfony | `.env`, `vendor`, `node_modules` (`.env.local` for Symfony) | — |
| WordPress (classic + Bedrock) | `.env`, `wp-config.php`, `vendor`, `node_modules` | `wp-content/uploads`, `web/app/uploads` |
| Drupal | `.env`, `vendor`, `node_modules` | `web/sites/default/files`, `sites/default/files` |
| Craft CMS | `.env`, `.env.php`, `vendor`, `node_modules` | `web/cpresources` |
| Generic | `.env`, `vendor`, `node_modules` | — |

Missing sources are skipped. Check **Save as default for this site** (or `devctl sites:worktree:config`) to persist symlink/copy paths.

```sh
devctl sites:worktree:add myapp.test feature/auth
devctl sites:worktree:add myapp.test hotfix/now --create
devctl sites:worktree:add --json . feature/x          # domain, id, or path (`.` = cwd)
devctl sites:worktrees myapp.test
devctl sites:worktree:rm myapp-feature-auth.test
```

**Worktree cards** on the Sites page show a dashed border, a parent-site link, and the branch name. The parent card shows an active-worktree count badge.

**Remove a worktree** via its **Remove worktree** button or `devctl sites:worktree:rm` — this deletes the directory, prunes the git worktree entry, and removes the Caddy vhost.

**Auto-detection:** Worktree directories that appear in your watch folder via `git worktree add` in the terminal are auto-discovered, recognised by their `.git` file pointer, linked to their parent site, and seeded with the same copy/symlink/env rewrite pipeline.

---

## Sharing a Site

Share a local site on a public `https://<random>.trycloudflare.com` URL. You do not need a Cloudflare account. Click **Share** on the site in the Sites page, or use the CLI:

```sh
devctl sites:share myapp.test     # start a tunnel and print the public URL
devctl sites:shares               # list shared sites
devctl sites:unshare myapp.test   # close the tunnel
```

The site row shows the public URL with **Copy** and **Stop** buttons. The first share downloads the `cloudflared` helper into `{serverRoot}/bin/`. Each shared site runs its own `cloudflared` [quick tunnel](https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/do-more-with-tunnels/trycloudflare/). The URL is random and changes each time you share.

Shares are kept in memory only. devctl closes every tunnel when the daemon stops, restarts, or updates. Deleting a site also stops its share. Anyone who has the URL can open the site, so stop the share when you are done.

**How requests reach PHP.** cloudflared connects to Caddy at `https://127.0.0.1:443`. It sends the site's own name as the `Host` header and as the TLS server name, so the normal site vhost answers and devctl adds no Caddy routes. The **Force HTTPS** redirect applies only to plain HTTP, so it does not fire. PHP sees the request like this:

| PHP `$_SERVER` key | Value |
|---|---|
| `HTTP_HOST`, `SERVER_NAME` | `myapp.test` |
| `HTTPS`, `HTTP_X_FORWARDED_PROTO` | `on`, `https` |
| `HTTP_X_FORWARDED_HOST` | `<random>.trycloudflare.com` |
| `HTTP_CF_CONNECTING_IP` | the visitor's IP address |
| `REMOTE_ADDR` | `127.0.0.1` |

Apps that check the host (WordPress `siteurl`, multi-tenant routing) keep working. But URLs that the app generates from the request host point to `https://myapp.test`, which a visitor cannot open.

**Laravel.** `url()`, `route()`, `asset()`, and redirects use the request host, not `APP_URL`. To make them use the public host, trust the local proxy. Laravel then reads `X-Forwarded-Host`:

```php
// bootstrap/app.php (Laravel 11+). Laravel 10: $proxies = '127.0.0.1' in app/Http/Middleware/TrustProxies.php
->withMiddleware(function (Middleware $middleware) {
    $middleware->trustProxies(at: '127.0.0.1');
})
```

Local browser requests send no `X-Forwarded-Host`, so they still use `myapp.test`. `APP_URL` is used where no request exists: queued jobs, mail sent from `artisan`, and `php artisan` commands. Links made there still point to `APP_URL`. To send public links from a queue, set `APP_URL` to the tunnel URL and restart the workers.

**Signed URLs.** The signature covers the full URL, host included. A signed URL works through the tunnel when it was made through the tunnel (with the trusted proxy above). A signed URL made with `APP_URL` (for example in a queued email) fails with 403 when it is opened on the tunnel host. Use relative signatures for links that must work on both hosts: `URL::signedRoute('name', $params, absolute: false)` with the `signed:relative` middleware.

**Vite.** `@vite` in dev mode loads assets from the Vite dev server, which visitors cannot reach. Run `npm run build` (and remove `public/hot`) before you share.

**WordPress.** WordPress makes links from its `home` and `siteurl` options. To serve the public host, add this to `wp-config.php` above "That's all, stop editing!":

```php
if (str_ends_with($_SERVER['HTTP_X_FORWARDED_HOST'] ?? '', '.trycloudflare.com')) {
    $_SERVER['HTTP_HOST'] = $_SERVER['HTTP_X_FORWARDED_HOST'];
    define('WP_HOME', 'https://' . $_SERVER['HTTP_HOST']);
    define('WP_SITEURL', WP_HOME);
}
```

---

## Tailnet access

A phone or another computer on your [Tailscale](https://tailscale.com) tailnet cannot resolve `*.test` names. `devctl sites:tailnet` serves a site on this machine's tailnet name with a valid HTTPS certificate:

```sh
devctl sites:tailnet myapp.test              # https://<machine>.<tailnet>.ts.net
devctl sites:tailnet api.test --port=8443    # https://<machine>.<tailnet>.ts.net:8443
devctl sites:tailnet:rm myapp.test
```

devctl adds a Caddy server for the site on a loopback port (`127.0.0.1` only), and runs `tailscale serve --bg --https=<port>` to that port. Tailscale issues the certificate and listens on the tailnet interface only, so the site and its app server are not on the LAN. Each site needs its own port. tailscaled keeps the setting across restarts; devctl adds the Caddy server again at startup. The site list shows the tailnet URL.

- **Requirements.** The `tailscale` CLI on your login shell `PATH` (or the Tailscale app for macOS), this machine signed in, MagicDNS on, and **HTTPS Certificates** on in the DNS page of the [admin console](https://login.tailscale.com/admin/dns). On Linux, let your user change the serve config once: `sudo tailscale set --operator=$USER`.
- **Headers.** The app gets the tailnet name in `Host` (PHP sites) or `X-Forwarded-Host` (proxy sites), and `X-Forwarded-Proto: https`. Trust the local proxy in the app so it makes links with the tailnet name (see [Sharing a Site](#sharing-a-site) for Laravel).
- **Removal.** Deleting the site also runs `tailscale serve --https=<port> off`.

---

## Workers

devctl keeps background processes running for each site, like `php artisan queue:work` or `npm run dev` in a terminal you never close. Add them in **Site settings → Workers** or with `devctl workers:add`. The site list shows each worker as a chip with its status and start, stop, and restart buttons.

| Type | Runs | With |
|---|---|---|
| `server` | `go run . serve` (Laravel Go only) | `SERVER_HOST` and `SERVER_PORT` from the site's proxy upstream |
| `queue` | `artisan queue:work`, or `go run . queue:work` | the site's PHP version (`{serverRoot}/bin/php8.x`), or Go |
| `horizon` | `artisan horizon` (PHP only) | the site's PHP version |
| `schedule` | `artisan schedule:work`, or `go run . schedule:work` | the site's PHP version, or Go |
| `vite` | `npm run dev` | the site's Node version (see [Node.js for each site](#nodejs-for-each-site)) |
| `custom` | any shell command (`/bin/sh -c`) | the `PATH` below |

`queue`, `schedule`, and `server` look at the app in the worker directory: an `artisan` file is a PHP Laravel app, and a `go.mod` that requires `go.laravel.com` is a [Laravel Go](#laravel-go-apps) app. A `server` worker can replace `go run . serve` with its own command (`--command="air"`) and still gets `SERVER_HOST` and `SERVER_PORT`.

A site has at most one worker of each built-in type and any number of custom workers. Every worker runs as the site user in the site directory, or in its [`app_dir`](#project-config-devctlyaml), under the same supervisor as the managed services:

- **Crash restarts.** A worker that exits is restarted. Repeated crashes soon after start wait longer each time (4 s, 8 s, 16 s, up to 1 min). A run that lasts 30 s resets the count.
- **Crash alerts.** After 3 crashes in a row the worker shows "crashed N times" and the dashboard sends a browser notification.
- **Restarts with devctl.** Started workers start again when the daemon starts. Stopped workers stay stopped.
- **Logs.** Each worker writes `{serverRoot}/logs/<domain>-<type>-<id>.log`, which the **Logs** page lists. Site settings shows the last lines; `devctl workers:logs` prints or follows them.
- **Process groups.** Stop and restart signal the whole process tree, so `npm` does not leave a Vite server holding its port.
- **Site removal.** Deleting a site (or its directory) stops and removes its workers.
- **PATH.** `{serverRoot}/bin` comes first, so `php8.4`, `composer`, `node`, and `npm` run the site's versions. Then comes the `PATH` of your interactive login shell (`$SHELL -i -l`, read again after a minute), so `go`, `cargo`, and Homebrew tools work as they do in a terminal. Then the daemon's own `PATH`.

Restart a worker after you change `.env`, the site PHP version, or the Node version. A queue worker loads your code once.

```sh
devctl workers:add myapp.test queue
devctl workers:add myapp.test vite
devctl workers:add myapp.test custom --command="php8.4 artisan reverb:start"
devctl workers:list
devctl workers:restart myapp.test queue
devctl workers:logs myapp.test vite --follow
```

### Vite HMR on https sites

`laravel-vite-plugin` writes the dev server URL (for example `http://[::1]:5173`) to `public/hot`, and the `@vite` Blade directive loads scripts from it. On the machine that runs devctl this works from `https://myapp.test`:

- Browsers treat `localhost`, `127.0.0.1`, and `[::1]` as potentially trustworthy (Secure Contexts spec), so an https page may load scripts and open the HMR WebSocket over plain http on loopback. Chrome and Firefox follow this. Safari is not verified.
- Current `laravel-vite-plugin` releases (checked in 3.2.1) allow CORS from `APP_URL` and any `*.test` origin by default. If the browser console shows a CORS error on an older plugin, set `server: { cors: true }` in `vite.config.js`.

From another computer (the router sends `*.test` to this machine) the browser cannot reach `localhost:5173`. Put the dev server behind a [proxy site](#proxy-sites) and point the HMR client at it:

```sh
devctl sites:proxy vite.myapp.test http://localhost:5173
```

```js
// vite.config.js
export default defineConfig({
  server: {
    hmr: { host: 'vite.myapp.test', protocol: 'wss', clientPort: 443 },
  },
  plugins: [laravel({ input: ['resources/css/app.css', 'resources/js/app.js'], refresh: true })],
})
```

`laravel-vite-plugin` then writes `https://vite.myapp.test:443` to `public/hot`. The page loads its scripts from that URL and opens the HMR WebSocket to `wss://vite.myapp.test`. Caddy sends both to port 5173. Use `localhost` in the upstream: Vite listens on `localhost` by default, which can be `::1` only, and Caddy tries every address of `localhost`. The same setup works on this machine.

### Laravel Go apps

A [Laravel Go](https://go.laravel.com) app is a Go HTTP server, not PHP. devctl finds it by its `go.mod` (`require go.laravel.com`) and shows it as **Laravel Go**. Serve it with a [proxy site](#proxy-sites) to its port and run it with workers. With a [`.devctl.yaml`](#project-config-devctlyaml) in the project root, devctl does all of it:

```yaml
app_dir: web                  # the app is in web/
proxy: http://127.0.0.1:8200  # Caddy sends myapp.test here
workers:
  - server                    # go run . serve, with SERVER_HOST=127.0.0.1 SERVER_PORT=8200
  - queue                     # go run . queue:work
  - schedule                  # go run . schedule:work
```

When the proxy upstream is a port on this machine, the server worker listens there, so `SERVER_HOST` and `SERVER_PORT` in the app's `.env` are not used. For hot reload, give the server its own command, for example `{type: server, command: "go run github.com/air-verse/air@latest"}`. `devctl doctor` checks that the workers find a `go` as new as the `go` line in each app's `go.mod`.

---

## Project config (.devctl.yaml)

A team can commit a `.devctl.yaml` in the site root that says how devctl runs the project, so a new checkout works the same on every machine. It is off by default. Turn it on in **Settings → Sites → Read .devctl.yaml project files** or with `devctl settings:set project_config_enabled=true`. While it is off, devctl does not read the file.

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/godismyjudge95/devctl/main/projectconfig/schema.json
php: "8.4"
node: "22"
public_dir: public
https: true
cors: false
spx: false
aliases: [www.myapp.test]
workers:
  - queue
  - vite
  - type: custom
    command: php8.4 artisan reverb:start
services: [mysql, redis, mailpit]
```

Every key is optional. A key that is not in the file leaves that value of the site alone.

| Key | Sets |
|---|---|
| `php` | PHP version of the site |
| `node` | Node version. devctl writes it to `.nvmrc`, which the `node`/`npm`/`npx` shims and Vite workers read |
| `public_dir` | Web root inside the project (empty for the project root) |
| `app_dir` | Directory inside the project where workers run, for an app in a subdirectory (empty for the project root) |
| `proxy` | Makes the site a [proxy site](#proxy-sites): a URL, or `{upstream: <url>, preserve_host: true}`. Removing the key does not change the site back; run `devctl sites:proxy:rm` |
| `https`, `cors`, `spx` | Force HTTPS, CORS header injection, SPX profiler |
| `aliases` | Extra host names |
| `workers` | The site's workers. devctl adds the missing ones and removes the ones not listed |
| `services` | Services the project needs. devctl does not install them by itself. Site settings lists the missing or stopped ones with **Install** and **Start** buttons |

A `.devctl.local.yaml` next to it (add it to `.gitignore`) overrides the shared file key by key, for example `php: "8.3"` on one machine.

- **When devctl applies it.** When it finds a site with the file, within about two seconds of a change to either file, at startup, and when you turn the setting on. A site that already matches is not touched.
- **Managed values.** Site settings shows "managed by .devctl.yaml" next to the values the file sets and makes those inputs read-only. Change them in the file.
- **Errors.** devctl checks the file before it applies anything. Site settings and `devctl sites:get` show the error with its line, for example `.devctl.yaml: line 3: php: "8" is not a PHP version like 8.4`.
- **Editor validation.** The JSON Schema is in the repository (`projectconfig/schema.json`) and at `http://127.0.0.1:4000/api/project-config/schema`. The `yaml-language-server` comment line makes VS Code, Zed, and other editors with the YAML language server use it.

`devctl sites:config:init <domain>` writes a `.devctl.yaml` from the current site settings (`--force` replaces an existing file).

---

## PHP Dumps

devctl sets `auto_prepend_file = {serverRoot}/devctl/prepend.php` for every installed PHP version, for PHP-FPM and for the `php` CLI wrapper. Your dumps go to devctl's dump receiver (default port `9912`) and show in the **Dumps** tab in real time. You do not change app code.

```php
dump($someVariable);             // shows in the Dumps tab and returns $someVariable
dd($a, $b);                      // shows both, then stops the script
collect($items)->dump();         // Laravel ->dump() / ->dd() helpers
Http::dump()->get($url);         // direct VarDumper::dump() calls
php_dd($someVariable);           // older alias of dump()
```

What devctl captures:

- `dump()`, `dd()`, and `php_dd()`. devctl defines them before Composer loads, so they win over `symfony/var-dumper`. Laravel `->dump()` / `->dd()` on collections, query builders, and `Str` call these functions. The Dumps tab shows the file and line of your call, not a `vendor/` file.
- Every direct `VarDumper::dump()` call (for example Laravel `Http::dump()` / `Http::dd()`) when the app has `symfony/var-dumper` in its `vendor/` directory. devctl installs its own VarDumper handler and sets `VAR_DUMPER_FORMAT=devctl`, so Laravel cannot replace the handler.
- Web requests, `php artisan` commands, queue workers, and child PHP processes. The CLI wrapper exports `PHPRC`, so `queue:listen`, Horizon, and Composer scripts load the same `php.ini`.

By default dumps go only to devctl. To also print them in the browser or terminal, turn on **Settings → PHP Dump Server → Also dump to the page**, or run `devctl settings:set dump_to_page=true`. The change applies to the next request.

To keep Symfony's own dumper (for example `VAR_DUMPER_FORMAT=server` for `server:dump`, or a test that calls `VarDumper::setHandler()`), set `VAR_DUMPER_FORMAT` yourself. devctl then leaves VarDumper alone. `dump()` and `dd()` still go to devctl.

No browser extension, no Xdebug, no configuration required.

![Dumps page](docs/screenshot-dumps.png)

---

## Request Inspector

The **Requests** page shows each PHP request, `php artisan` command, and queued job as one unit: SQL queries (SQL, bindings, duration, and the app file and line that ran them), dumps, logs, exceptions, dispatched jobs, cache hits and misses, outgoing HTTP calls, and rendered views. You do not change app code. Click a `file:line` to open it in your editor.

![Requests page listing requests, a job, and a command with N+1, duplicate, and slow flags](docs/screenshot-requests.png)

![Request detail with an N+1 query flagged at its file and line](docs/screenshot-request-detail.png)

devctl flags these problems:

| Problem | Rule | Setting (default) |
|---|---|---|
| N+1 | The same query shape from the same file and line, N or more times | `inspector_n_plus_one_min` (3) |
| Duplicate | The same SQL with the same bindings, twice or more | |
| Slow query | One query takes this long or longer | `inspector_slow_query_ms` (100) |
| Slow request | The request, command, or job takes this long or longer | `inspector_slow_request_ms` (1000) |

The prepend file loads a small PHP agent, `{serverRoot}/devctl/inspector.php`, that uses the `opentelemetry` extension in the devctl PHP builds. Laravel apps get every event kind on PHP 8.1+. Other apps (plain PDO, mysqli, curl) get queries, outgoing HTTP calls, and fatal errors on PHP 8.2+. PHP 8.0 and 7.x are not covered. In the CLI, the agent records `artisan` commands and the jobs of `queue:work` and Horizon; it skips Composer, PHPUnit, and Pest. HTTP responses get an `X-Devctl-Request-Id` header with the unit id.

devctl keeps the newest 200 units (and at most 64 MB) in memory, so they are gone after a devctl restart. Turn the inspector off, change the thresholds, or set the editor link (`editor_url`, for example `vscode://file/{file}:{line}` or `phpstorm://open?file={file}&line={line}`) in **Settings → Request inspector**. Changes apply to the next request.

```sh
devctl requests:list --problems   # recent requests with problems
devctl requests:show <id>         # one request with all its events
devctl requests:problems          # every N+1, duplicate, and slow query in recent requests
devctl requests:watch --json      # one JSON line per finished request
```

---

## SPX Profiler

devctl includes native support for [SPX](https://github.com/NoiseByNorthwest/php-spx), a low-overhead PHP profiler. SPX is compiled directly into devctl's custom PHP binaries (available for PHP 8.0–8.6). It has zero overhead when not actively profiling. Legacy PHP 7.x builds ship without SPX.

### Enabling SPX for a site

1. Open a site's settings dialog (gear icon on the site card).
2. Toggle **SPX Profiling** on and save. devctl rewrites the PHP-FPM ini and restarts the pool.

Once enabled, the **Profiler** navigation item appears in the sidebar.

### Triggering a profile

Activate profiling for a specific request by sending the `SPX_ENABLED=1` and `SPX_KEY=dev` cookies, or as query parameters:

```
https://mysite.test/some/page?SPX_ENABLED=1&SPX_KEY=dev
```

The profile is saved to `{serverRoot}/php/{version}/spx-data/` and appears in the Profiler tab automatically.

### Profiler views

| Tab | Description |
|---|---|
| Flat Profile | Sorted table of all called functions with exclusive/inclusive time and call count |
| Flamegraph | SVG call stack visualization — hover for details, colour by call depth |
| Timeline | Chronological call timeline with function name labels |
| Metadata | Request URL, duration, peak memory, and other profiler metadata |

Profiles can be cleared from the UI at any time.

![SPX Profiler showing profile list and flat profile detail](docs/screenshot-spx.png)

---

## Mail

Mailpit provides a local SMTP server and web UI for catching all outbound email from your PHP sites.

- **SMTP**: `127.0.0.1:1025` — configure your app's `MAIL_HOST` / `MAIL_PORT` to this address
- **Web UI**: `http://127.0.0.1:8025` — or click the **Mail** link in the devctl sidebar
- **Storage**: emails are stored at `{serverRoot}/mailpit/data/`

For Laravel, set in your `.env`:

```env
MAIL_MAILER=smtp
MAIL_HOST=127.0.0.1
MAIL_PORT=1025
```

Mailpit is configured via `MP_*` environment variables in `{serverRoot}/mailpit/config.env`. Click the file icon on the Mailpit row in the Services tab to edit this file directly.

![Mail page showing inbox and message detail](docs/screenshot-mail.png)

---

## Config Editor

Every config-enabled service has a file icon in the Services tab that opens a full-screen config editor powered by CodeMirror 6.

**Features:**

- Syntax highlighting and line numbers
- Ctrl+F in-editor search
- **Save & Restart** button — writes the file and restarts the service in one click
- Ctrl+S keyboard shortcut for Save & Restart

**Config-enabled services:**

| Service | Config file(s) |
|---|---|
| Valkey | `valkey.conf` |
| MySQL | `my.cnf` |
| Meilisearch | `config.toml` |
| Typesense | `typesense.ini` |
| Mailpit | `config.env` |
| ClickHouse | `config.xml`, `users.xml` (two tabs) |
| PostgreSQL | `postgresql.conf`, `pg_hba.conf` (two tabs) |
| PHP-FPM | `php.ini`, `php-fpm.conf` (two tabs) |

---

## Logs

The **Logs** tab streams the tail of any service log file directly in the browser. Select a log from the left-hand list to open it in the viewer pane.

- All service logs are stored under `{serverRoot}/logs/` and listed automatically.
- The viewer streams new lines in real time via SSE — no manual refresh needed.
- **Clear** truncates the selected log file to zero bytes.
- On mobile, the list and viewer are separate panes with a back button.

![Logs page showing log file list and viewer](docs/screenshot-logs.png)

---

## Browser Notifications

devctl fires native desktop notifications when events occur while you are on another tab.

| Event | Behaviour |
|---|---|
| New dump | Fires when you are not on the Dumps page. Multiple dumps within 1.5 s are collapsed into one count notification. Clicking navigates to that dump. |
| New email | Fires when you are not on the Mail page. Bursts are collapsed. Clicking navigates to the Mail page. |
| Worker crash loop | Fires once when a site worker crashes 3 times in a row. Clicking opens the site settings. |

Notification permission is requested automatically on first load. devctl uses the **Service Worker Notification API** when supported, with a direct `Notification` API fallback for browsers without service worker support.

## PWA (Install as an App)

The devctl dashboard is a Progressive Web App. Chrome and Edge will show an **Install app** button at the bottom of the sidebar when the PWA criteria are met. Clicking it installs devctl as a standalone desktop app — no browser chrome, its own window and taskbar entry, and the devctl icon in your launcher.

Installed assets:

| Asset | Details |
|---|---|
| App icon | 192×192 and 512×512 PNG icons, plus maskable variants for Android adaptive icon support |
| Apple touch icon | 180×180 PNG, used when adding to an iOS home screen |
| Theme colour | `#2563eb` (devctl blue) — colours the Android/Chrome address bar |
| Display mode | `standalone` — hides browser chrome when installed |

The service worker registers automatically on first load. It has no caching strategy (devctl is a local-only tool — offline support is unnecessary) but satisfies the browser's PWA installability criteria with proper `install` and `activate` lifecycle events.

---

## Elevation

Day-to-day devctl runs as your user.

**Linux** uses two systemd **system** units:

- `devctl.service` — dashboard as your site user, no bind capability
- `devctl-elevate.service` — `devctl elevate daemon` as your site user with `AmbientCapabilities=CAP_NET_BIND_SERVICE` so Caddy (and later other bind-privileged services) can listen on 80/443 including HTTP/3

**macOS** uses a user LaunchAgent (`ai.devctl`) for the dashboard and a system LaunchDaemon (`ai.devctl.elevate`) for `devctl elevate daemon` (root, so Caddy can bind 80/443). Guest NAT to the internet does not hit those listen sockets.

One-shot privileged OS setup uses **typed elevate targets** (sudo only for these):

```sh
sudo devctl elevate              # trust + resolver + ports (default)
sudo devctl elevate trust        # install Caddy local CA into the system trust store
sudo devctl elevate resolver     # systemd-resolved drop-in (Linux) or /etc/resolver/<tld> (macOS)
sudo devctl elevate ports        # install/start the elevate daemon unit (binds 80/443)
sudo devctl elevate daemon       # run the elevate supervisor in the foreground (also the unit ExecStart)
sudo devctl elevate install      # Linux: units + enable + apt allowlist deps + resolver
sudo devctl unelevate            # reverse trust + resolver + stop the elevate daemon
devctl elevate:status            # no root — show which targets are configured
```

Under the hood, `sudo devctl elevate` re-invokes `devctl helper <op>` for each audited one-shot operation. The dashboard daemon **refuses to run as root**. `devctl elevate daemon` is the long-lived privileged supervisor.

Self-update and API restart re-exec the process in place — **no sudo** after an update.

---

## CLI

The devctl binary doubles as a CLI that talks to the running daemon at `127.0.0.1:4000` (or `$DEVCTL_ADDR`). Day-to-day commands work without root. On Linux, `elevate` / `unelevate` / `install` / `uninstall` need sudo. On macOS, only `elevate` / `unelevate` need sudo.

```sh
devctl services:list              # list all services and status
devctl services:install mailpit   # install an available service
devctl services:restart caddy     # restart a service
devctl sites:list                 # list all sites
devctl sites:php myapp.test 8.4   # switch PHP version for a site
devctl sites:new shop --template=laravel --starter-kit=react  # new project + vhost
devctl sites:worktree:add myapp.test feature/auth  # new worktree + vhost
devctl sites:share myapp.test     # public trycloudflare.com URL for a site
devctl logs:tail caddy --follow   # stream the tail of a log live
devctl mail:list                  # list captured emails
devctl mail:wait --to=me@app.test # block until a new email arrives (sign-up flows)
devctl settings:get               # show all settings
devctl settings:set devctl_port=4001  # change a setting (key=value)
devctl helpers:list               # list installed CLI helpers
devctl helpers:install mago       # download mago into the shared bin dir
devctl node:install 22            # install Node 22 (node/npm/npx follow each site's .nvmrc)
devctl workers:add myapp.test queue  # keep artisan queue:work running for a site
devctl php:settings               # show PHP ini settings
devctl php:set memory_limit=512M  # update a PHP ini setting
devctl db:connection              # DB settings and URL of the site in the cwd
devctl db:export > dump.sql       # dump the site database (from its .env)
devctl php:ini:set 8.4 opcache.jit tracing  # set any php.ini directive for one version
devctl php:xdebug 8.4 on           # Xdebug for PHP 8.4 (trigger mode, restarts that pool)
devctl dns:status                 # check systemd-resolved DNS setup
devctl dumps:list                 # list recent dumps
devctl requests:problems          # N+1, duplicate, and slow queries in recent requests
devctl spx:profiles               # list recent SPX profiler captures
sudo devctl elevate trust         # trust Caddy's internal CA (privileged)
devctl elevate:status             # show elevate targets
devctl doctor                     # check the environment (exit 1 on failure)
devctl doctor:fix                 # apply the safe, unprivileged fixes
devctl devctl:update              # check GitHub now for a newer devctl and install it
devctl devctl:update --check      # only check; install nothing
devctl devctl:skill               # generate an OpenCode CLI skill file
devctl mcp:install                # print the MCP config for Claude Code, Cursor, OpenCode, Zed, VS Code
```

### Global flags

| Flag | Description |
|---|---|
| `--json` | Output raw JSON instead of formatted text (works on every command) |
| `--addr=host:port` | Override the daemon address (default: `127.0.0.1:4000`, or `$DEVCTL_ADDR`) |
| `--help` | Show help for a specific command |

### Available commands

| Namespace | Command | Description |
|---|---|---|
| `services` | `services:list` | List all managed services and their status |
| | `services:available` | List services that can be installed |
| | `services:install <id>` | Install an available service |
| | `services:start <id>` | Start a stopped service |
| | `services:stop <id>` | Stop a running service |
| | `services:restart <id>` | Restart a service |
| | `services:update <id>` | Update an installed service to the latest version |
| | `services:credentials <id>` | Show connection credentials for a service |
| `sites` | `sites:list` | List all managed sites |
| | `sites:get <domain>` | Show full details for a site |
| | `sites:new <name> --template=<laravel\|statamic\|wordpress\|php>` | Create a project from a template, its database and `.env`, and its site |
| | `sites:php <domain> <version>` | Switch the PHP version for a site |
| | `sites:spx <domain> enable\|disable` | Enable or disable the SPX profiler for a site |
| | `sites:cors <domain> enable\|disable` | Enable or disable Caddy CORS header injection for a site |
| | `sites:branches <domain>` | List git branches for a site |
| | `sites:worktrees [domain]` | List worktrees for a site, or every worktree |
| | `sites:worktree:add <domain> <branch>` | Create a worktree site. Rewrite URLs in `.env`. Copy `vendor` and `node_modules` only when the lockfile matches |
| | `sites:worktree:rm <domain>` | Remove a worktree (git + directory + vhost) |
| | `sites:worktree:config <domain>` | Show or save default copy/symlink paths |
| | `sites:share <domain>` | Share a site on a public `trycloudflare.com` URL (no account) |
| | `sites:unshare <domain>` | Stop sharing a site and close its tunnel |
| | `sites:shares` | List shared sites and their public URLs |
| | `sites:config:init <domain> [--force]` | Write `.devctl.yaml` from the current site settings |
| | `sites:proxy <domain> <url> [--preserve-host]` | Create or update a proxy site that forwards to a local port or URL (WebSockets too). A PHP site becomes a proxy site |
| | `sites:proxy:rm <domain>` | Remove the proxy: a site with a directory becomes a PHP site again, a site without one is deleted |
| | `sites:tailnet <domain> [--port=443]` | Serve a site with HTTPS on this machine's Tailscale name |
| | `sites:tailnet:rm <domain>` | Stop serving a site on the tailnet |
| `helpers` | `helpers:list` | List installed CLI helpers and versions |
| | `helpers:available` | List helpers that can be installed |
| | `helpers:install <id>` | Download and install a helper |
| | `helpers:update <id>` | Update a helper to the latest version |
| | `helpers:uninstall <id>` | Remove an installed helper |
| `node` | `node:list` | List installed Node.js versions and the sites that use each |
| | `node:install <version>` | Install a Node.js version with fnm (`22`, `20.11.1`, `lts`, `lts/<name>`, `latest`) |
| | `node:uninstall <version>` | Remove an installed Node.js version |
| `workers` | `workers:list [domain]` | List site workers and their status |
| | `workers:add <domain> <type> [--command=...]` | Add a worker (`queue`, `horizon`, `schedule`, `vite`, `custom`) and start it |
| | `workers:remove <domain> <type\|id>` | Stop a worker and remove it |
| | `workers:start <domain> <type\|id>` | Start a worker (it starts with devctl again) |
| | `workers:stop <domain> <type\|id>` | Stop a worker (it stays stopped) |
| | `workers:restart <domain> <type\|id>` | Restart a worker |
| | `workers:logs <domain> <type\|id> [--lines=N] [--follow]` | Show or follow a worker log |
| `php` | `php:versions` | List installed PHP versions and their FPM status |
| | `php:settings [all\|<version>] [--version=<ver>]` | Show PHP ini settings for all versions or one version |
| | `php:set <key=value>... [--version=<ver>]` | Update PHP ini settings for all versions or one version |
| | `php:ini:list [all\|<version>]` | List the php.ini directives devctl manages |
| | `php:ini:set <all\|version> <key> <value>` | Set a php.ini directive for all versions or one version |
| | `php:ini:unset <all\|version> <key>` | Remove a php.ini directive that devctl manages |
| | `php:xdebug <version> on\|off [--mode=<modes>]` | Turn Xdebug on or off for one PHP version (restarts only that FPM pool) |
| `postgres` | `postgres:extensions` | List managed PostgreSQL extensions and status |
| | `postgres:extensions:ensure` | Install missing extension files and wire SQL objects |
| `db` | `db:list [engine]` | List databases on one engine, or on every running engine |
| | `db:create <engine> <name>` | Create a database |
| | `db:drop <engine> <name> [--force]` | Drop a database. Asks first; needs `--force` when stdin is not a terminal. System databases are refused |
| | `db:duplicate <engine> <src> <dst>` | Copy a database (schema and data) |
| | `db:import <engine> <name> <file\|-> [--create]` | Stream a `.sql` or `.sql.gz` dump (or stdin) into MySQL or PostgreSQL |
| | `db:export <engine> <name> [file]` | Full `mysqldump` / `pg_dump` to a file, or to stdout without one |
| | `db:query <engine> <name> <sql> [--limit=N]` | Run SQL and print a table (`--json` for rows) |
| | `db:connection [domain]` | Show a site's database connection and URL from its `.env` |
| `logs` | `logs:list` | List available log files |
| | `logs:tail <id> [--bytes=N] [--follow]` | Show the tail of a log file; `--follow` streams live |
| | `logs:clear <id>` | Clear (truncate) a log file |
| `dumps` | `dumps:list [--domain=]` | List recent variable dumps |
| | `dumps:clear` | Delete all dumps |
| `requests` | `requests:list [--site=] [--kind=] [--problems] [--limit=20]` | List recent requests, commands, and jobs from the request inspector |
| | `requests:show <id>` | Show one request with its queries, dumps, logs, exceptions, jobs, cache, HTTP calls, views, and problems |
| | `requests:problems [--site=] [--kind=] [--limit=50]` | List N+1, duplicate, and slow problems across recent requests |
| | `requests:watch [--site=] [--kind=] [--problems]` | Print each request as it finishes (`--json`: NDJSON) |
| `spx` | `spx:profiles [--domain=]` | List recent SPX profiler captures |
| | `spx:profile <key>` | Show CPU hotspot functions for an SPX profile |
| `mail` | `mail:list [--to=X] [--from=X] [--subject=X] [--since=15m] [--limit=N]` | List recent emails captured by Mailpit, optionally filtered |
| | `mail:get <id\|latest> [--format=text\|html\|raw\|json]` | Show the full content of an email |
| | `mail:latest [filters] [--format=…]` | Show the newest email (or the newest that matches the filters) |
| | `mail:wait [filters] [--timeout=30s]` | Wait for a new matching email, print it, exit 1 on timeout |
| | `mail:links <id\|latest>` | Print every URL in an email (text and HTML parts) |
| | `mail:attachments <id\|latest>` | List the attachments of an email |
| | `mail:attachment <id\|latest> <part> --out=<file>` | Save one attachment (`--out=-` writes to stdout) |
| | `mail:delete <id>[,<id>...]` | Delete one or more emails by ID |
| | `mail:clear` | Delete all emails from Mailpit |
| `dns` | `dns:status` | Check whether systemd-resolved is configured for `*.test` |
| | `dns:setup` | Configure systemd-resolved (or returns `needs_elevation` → use `elevate resolver`) |
| | `dns:teardown` | Remove the systemd-resolved `*.test` DNS configuration |
| `tls` | `tls:trust` | Trust Caddy's internal CA (prefer `sudo devctl elevate trust`) |
| `elevate` | `elevate [target]` | Grant OS privileges: `trust`, `resolver`, `ports`, `install` (requires sudo) |
| | `unelevate [target]` | Reverse elevate targets (requires sudo) |
| | `elevate:status` | Show which elevate targets are configured |
| `doctor` | `doctor` | Check daemon, elevate daemon, Caddy, ports, DNS, TLS trust, PHP, sites, Go for Laravel Go sites, PATH, configs, updates, and disk space. Exits 1 when a check fails |
| | `doctor:fix [check-id...]` | Apply the safe, unprivileged fixes, then re-check. Root fixes print the `sudo devctl elevate …` command |
| `settings` | `settings:get` | Show all devctl settings |
| | `settings:set <key=value>...` | Update devctl settings |
| `mcp` | `mcp` | Run the MCP server on stdio (started by the agent app) |
| | `mcp:install [--client=…] [--write]` | Print the MCP config for Claude Code, Cursor, OpenCode, Zed, and VS Code. `--write` adds it to their config files |
| `devctl` | `devctl:update [--check]` | Check GitHub now for a newer devctl release and install it. `--check` only reports |
| | `devctl:skill` | Generate the agent skill and refresh the `<devctl>` block in AGENTS.md |

In a site directory, `db:*` commands default `<engine>` and `<name>` to `DB_CONNECTION` and `DB_DATABASE` in the site `.env`. Engine names follow Laravel too: `pgsql` means `postgres`, and `mariadb` uses the MySQL server. `devctl db:query "SELECT 1"` runs against the site database; `devctl db:query mysql shop "SELECT 1"` names one. Import and export stream the dump, so file size does not change memory use, and show progress on a terminal. A failed export leaves no partial file.

### OpenCode integration

Run `devctl devctl:skill` once to write an OpenCode skill file to `~/.agents/skills/devctl-cli/SKILL.md`. The same command refreshes the `<devctl>` block in `~/.agents/AGENTS.md` (same pattern as Context7). The daemon silently regenerates both on every startup if they already exist.

### MCP server

`devctl mcp` is an MCP server on stdio. Like the CLI, it is a client of the daemon API, so it needs no root. It has ten tools (`sites`, `services`, `php`, `db`, `mail`, `logs`, `dumps`, `requests`, `doctor`, `settings`). Each tool takes an `action` (the CLI command name after the namespace, for example `worktree:add`) and `args` (the CLI arguments). The tool list costs about 1.4k tokens; `action=help` returns the full usage of a tool when the agent needs it. Lists are paged (`offset`, `limit`, 50 items by default) and a response stops at 16 KB. Actions that delete data (`db:drop`, `db:import`, `mail:delete`, `mail:clear`, `logs:clear`, `dumps:clear`, `helpers:uninstall`, `sites:worktree:rm`, `sites:proxy:rm`) need `confirm: true`. Commands that need root or replace the binary (`elevate`, `tls:trust`, `dns:setup`, `devctl:update`) and the streaming `requests:watch` are not in MCP.

```sh
devctl mcp:install                          # print the config for each client
devctl mcp:install --write                  # add it to every client that is set up
devctl mcp:install --client=cursor --write  # add it to one client
```

`--write` keeps the other entries in the file. It refuses a file with comments (JSONC, common for Zed and VS Code); paste the printed config by hand there.

---

## Ports

All ports bind to `127.0.0.1` by default (loopback only). Ports marked configurable can be changed from the Settings tab.

| Port | Service | Configurable |
|---|---|---|
| `127.0.0.1:4000` | devctl dashboard | Yes — Settings → Dashboard |
| `:80` / `:443` | Caddy (both OS; elevate daemon) | No |
| `127.0.0.1:2019` | Caddy Admin API | Yes — Settings |
| `127.0.0.1:5354` | DNS server (UDP+TCP) | Yes — Services → DNS → Settings |
| `127.0.0.1:9912` | PHP dump receiver and request inspector (TCP) | Yes — Settings → PHP Dump Server |
| `127.0.0.1:6379` | Valkey | No |
| `127.0.0.1:5432` | PostgreSQL | No |
| `127.0.0.1:3306` | MySQL | No |
| `127.0.0.1:7700` | Meilisearch | No |
| `127.0.0.1:8108` | Typesense | No |
| `127.0.0.1:8025` | Mailpit web UI | Yes |
| `127.0.0.1:1025` | Mailpit SMTP | Yes |
| `127.0.0.1:7383` | Laravel Reverb | No |
| `127.0.0.1:9900` | MaxIO S3 API | No |
| `127.0.0.1:8123` | ClickHouse HTTP | No |
| `127.0.0.1:9000` | ClickHouse native TCP | No |

---

## Data Paths

All devctl runtime data lives under `{serverRoot}`, which defaults to `{sitesDir}/server` (`~/ddev/sites/server` on Linux, `~/Code/sites/server` on macOS). The sites directory is chosen during `devctl install` and stored in the SQLite database.

`{serverRoot}` is set as `DEVCTL_SERVER_ROOT` in the systemd unit (Linux) or LaunchAgent plist (macOS) and is the single source of truth — it is never hardcoded.

| Path | Contents |
|---|---|
| `{serverRoot}/devctl/devctl.db` | SQLite database (sites, settings, dumps) |
| `{serverRoot}/devctl/prepend.php` | PHP auto-prepend for dumps |
| `{serverRoot}/devctl/inspector.php` | Request inspector agent that the prepend loads (absent when the inspector is off) |
| `{serverRoot}/devctl/devctl` | devctl binary (default install location) |
| `{serverRoot}/bin/` | Shared bin dir on `PATH` — devctl symlinks and auto-downloaded tools (sqlite3, …) |
| `{serverRoot}/logs/` | Service log files (`caddy.log`, `dns.log`, `mysql.log`, …) |
| `{serverRoot}/caddy/` | Caddy binary, env file, internal CA data |
| `{serverRoot}/valkey/` | Valkey binary, `valkey.conf`, data |
| `{serverRoot}/postgres/` | PostgreSQL binaries, extension files, `data/` directory |
| `{serverRoot}/mysql/` | MySQL binaries, `data/` directory |
| `{serverRoot}/meilisearch/` | Meilisearch binary, `config.toml`, index data |
| `{serverRoot}/typesense/` | Typesense binary, `typesense.ini`, data |
| `{serverRoot}/mailpit/` | Mailpit binary, `config.env`, email storage |
| `{serverRoot}/reverb/` | Laravel app that runs `php artisan reverb:start` |
| `{serverRoot}/maxio/` | MaxIO binary, `config.env`, object data |
| `{serverRoot}/clickhouse/` | ClickHouse binary, `config.xml`, `users.xml`, data |
| `{serverRoot}/php/ca-bundle.crt` | Combined OS + Caddy local CA bundle (PHP `openssl.cafile` / `curl.cainfo`) |
| `{serverRoot}/php/{version}/` | PHP static binary, `php.ini`, `php-fpm.conf`, SPX data |
| `/etc/systemd/system/devctl.service` | Linux dashboard unit |
| `/etc/systemd/system/devctl-elevate.service` | Linux elevate daemon (Caddy bind) |
| `~/Library/LaunchAgents/ai.devctl.plist` | macOS LaunchAgent |
| `/Library/LaunchDaemons/ai.devctl.elevate.plist` | macOS elevate daemon (Caddy bind) |
| `/etc/profile.d/devctl.sh` | Linux: adds `{serverRoot}/bin` to `PATH` for all users |

---

## Contributing & Development

### Tech stack

| Layer | Choice |
|---|---|
| Backend | Go 1.25, stdlib `net/http` (no third-party router) |
| Database | SQLite (`modernc.org/sqlite`), sqlc (codegen), goose (migrations) |
| Frontend | Vue 3, TypeScript, Pinia, Vite 7, Tailwind CSS v4, shadcn-vue |
| Proxy / TLS | Caddy with internal CA, wildcard `*.test` certs |
| Service unit | systemd `devctl` + `devctl-elevate` (Linux); LaunchAgent `ai.devctl` + LaunchDaemon `ai.devctl.elevate` (macOS) |

### Build commands

```sh
make dev          # go run . (backend only, no frontend rebuild)
make dev-ui       # Vite HMR dev server (frontend only)
make build        # build-ui + go build
make install      # build + install binary + parent unit (Linux uses sudo internally; macOS does not)
make sqlc         # regenerate db/queries/*.go from db/queries/*.sql
make db-migrate   # apply goose migrations to {serverRoot}/devctl/devctl.db
```

### Testing

Integration tests must not run against the host dashboard at `http://127.0.0.1:4000`. They run inside a Linux machine:

- **Linux host:** Incus container (`scripts/test-env.sh`)
- **macOS host:** an existing VMPal Linux VM (`scripts/test-env-vmpal.sh`) when Incus is not installed. The VM is `DEVCTL_VMPAL_VM` (default `Linux`). Run `make test-env-setup` once to install the test tooling in it.

```sh
make build
make test-env                    # one terminal — starts the machine, blocks until Ctrl+C
DEVCTL_CONTAINER=devctl-test-xxx make test-api   # other terminal
```

On macOS, `make test-env` cross-compiles `linux/arm64`, starts the VM, and takes the VMPal snapshot `devctl-test-env` before it installs devctl. `make test-cleanup` / `make test-cleanup-all` destroy Incus containers, or revert the VMPal VM to that snapshot, delete the snapshot, and suspend the VM, so the VM ends as it was. Only one VMPal guest runs at a time on this Mac: other agents share the same VMs.

### Package layout

| Package | Responsibility |
|---|---|
| `main.go` | Entry point, subsystem wiring, graceful shutdown, update checker |
| `api/` | HTTP handlers, route registration (`api/server.go`), SSE, WebSocket |
| `services/` | Static service registry, exec manager, status poller, process supervisor |
| `sites/` | Site CRUD (SQLite), Caddy Admin API client, fsnotify watcher |
| `php/` | PHP-FPM version detection, install/uninstall, php.ini read/write |
| `dumps/` | TCP dump receiver, WebSocket broadcast hub, SQLite store |
| `install/` | Idempotent service installers — one file per service |
| `config/` | `config.Load()`, static default service definitions (`defaults.go`) |
| `paths/` | Single source of truth for all filesystem paths |
| `dnsserver/` | Built-in DNS server goroutine |
| `cli/` | CLI command registry, HTTP client, lipgloss output, per-namespace command files |
| `selfinstall/` | `devctl install` / `devctl uninstall` sub-commands |
| `db/` | SQLite open, goose migrations (`db/migrations/`), sqlc queries (`db/queries/`) |
| `frontend/` | Vue 3 SPA — `src/lib/api.ts` (all fetch wrappers), `src/stores/` (Pinia) |

### Key conventions

- **No third-party HTTP router** — use Go 1.22+ `METHOD /path/{param}` syntax in `net/http`.
- **No CGO** — `modernc.org/sqlite` is pure Go.
- **Frontend is embedded** in the binary via `//go:embed ui/dist`; run `make build-ui` before `go build` for a working UI.
- **All REST calls** in the frontend go through `frontend/src/lib/api.ts` — never call `fetch()` directly in components or stores.
- **Never hardcode paths** — always use the `paths` package or `DEVCTL_SERVER_ROOT`.
- The daemon **refuses to run as root**. Privileged one-shots use `sudo devctl elevate`.

### Screenshots

The dashboard is fully responsive. On narrow viewports the sidebar collapses into a slide-in drawer and service lists switch to a card layout.

<p align="center">
  <img src="docs/screenshot-mobile-services.png" width="200" alt="Services page on mobile">
  <img src="docs/screenshot-mobile-sites.png" width="200" alt="Sites page on mobile">
  <img src="docs/screenshot-mobile-mail.png" width="200" alt="Mail page on mobile">
  <img src="docs/screenshot-mobile-dumps.png" width="200" alt="Dumps page on mobile">
  <img src="docs/screenshot-mobile-spx.png" width="200" alt="SPX Profiler on mobile">
  <img src="docs/screenshot-mobile-logs.png" width="200" alt="Logs page on mobile">
  <img src="docs/screenshot-mobile-settings.png" width="200" alt="Settings page on mobile">
  <img src="docs/screenshot-mobile-maxio.png" width="200" alt="MaxIO on mobile">
  <img src="docs/screenshot-mobile-databases.png" width="200" alt="Databases explorer on mobile">
  <img src="docs/screenshot-mobile-helpers.png" width="200" alt="Helpers catalog on mobile">
  <img src="docs/screenshot-mobile-requests.png" width="200" alt="Requests on mobile">
  <img src="docs/screenshot-mobile-request-detail.png" width="200" alt="Request detail on mobile">
  <img src="docs/screenshot-mobile-new-project.png" width="200" alt="New site wizard on mobile">
  <img src="docs/screenshot-mobile-doctor.png" width="200" alt="Doctor on mobile">
</p>

Additional screenshots:

![Settings page](docs/screenshot-settings.png)

![Doctor page with failed, warning, and passed checks](docs/screenshot-doctor.png)

---

## License

MIT
