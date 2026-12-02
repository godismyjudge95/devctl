---
name: create-release
description: Full workflow for tagging and publishing a devctl release, a PHP binaries release, or a Postgres extensions release — versioning, release note generation from TODO.md, clearing TODO.md completed items, and the exact git/GitHub CLI steps for each release type.
license: MIT
compatibility: opencode
metadata:
  concerns: release, versioning, changelog, php-binaries
---

## Overview

There are three independent release types in this repo:

| Release type | Tag format | GitHub Actions triggered | Binary attached |
|---|---|---|---|
| devctl binary | `v1.2.3` | `release.yml` | `devctl-linux-x86_64` and `devctl-macos-aarch64` |
| PHP binaries | `php-binaries-YYYYMMDD.N` | `build-php.yml` | `php-{ver}-{cli,fpm}-linux-x86_64` for 7.0–8.6, `php-{ver}-{cli,fpm}-macos-aarch64` for 8.0–8.6, plus `php-binaries.json` |
| Postgres extensions | `pg-extensions-YYYYMMDD.N` | `build-pg-extensions.yml` | `pg-extensions-pg{PG}-{linux-x86_64,linux-aarch64,macos-aarch64}.tar.gz` |

They are independent — you can do either or both. PHP binaries now use unique immutable tags, and devctl discovers the newest `php-binaries-*` release plus its `php-binaries.json` manifest at install/update time.

---

## 1. devctl Release

### 1.1 Determine the version

Use [semver](https://semver.org/):
- **Patch** (`v1.0.x`) — bug fixes only, no new features.
- **Minor** (`v1.x.0`) — new user-visible features, backward-compatible.
- **Major** (`vx.0.0`) — breaking changes.

Check the last tag to determine the next version:
```sh
git tag --sort=-version:refname | head -5
```

### 1.2 Generate release notes from TODO.md

Release notes come from **everything currently in the Completed section** of `TODO.md`. The Completed section acts as a release buffer — items accumulate there between releases and are cleared on each release.

Convert each item into a concise one-line bullet. Strip the `*(completed …)*` timestamps — they're internal. Format:

```markdown
## What's changed

- Short description of change one
- Short description of change two
- Bug fix: brief description

## Full changelog
https://github.com/godismyjudge95/devctl/compare/vPREV...vNEW
```

### 1.3 Clear the Completed section and commit TODO.md

After drafting the release notes, **remove all items from the Completed section** of `TODO.md`, leaving the section header empty. Also remove any stale/abandoned items from the backlog if they are no longer relevant.

In `CHANGELOG.md`, rename `## Unreleased` to `## vNEW — YYYY-MM-DD` and add an empty `## Unreleased` above it. Commit `CHANGELOG.md` with `TODO.md`.

Commit the result:

```sh
git add TODO.md CHANGELOG.md
git commit -m "chore: prepare vX.Y.Z release"
```

### 1.4 Tag and push

```sh
# Make sure the tree is clean and on main
git status
git checkout main
git pull

# Tag (after the TODO.md commit above)
git tag vX.Y.Z
git push origin main vX.Y.Z
```

### 1.5 Publish the GitHub release

Use the `gh` CLI to create the release in one step. Write the release notes to a temp file first, then pass it to `gh`:

```sh
cat > /tmp/release-notes.md << 'EOF'
## What's changed

- Short description of change one
- Short description of change two
- Bug fix: brief description

## Full changelog
https://github.com/godismyjudge95/devctl/compare/vPREV...vNEW
EOF

gh release create vX.Y.Z \
  --title "vX.Y.Z" \
  --notes-file /tmp/release-notes.md
```

`release.yml` will fire automatically. It builds Linux (`ubuntu-24.04`) and macOS (`macos-26` Apple silicon) in parallel, then a follow-up job attaches `devctl-linux-x86_64` and `devctl-macos-aarch64`. Use **workflow_dispatch** to test the builds without attaching files.

> **Note:** If you need to move the tag after creation (e.g. because a commit was made after tagging), delete and re-create the tag, then re-publish the release — moving a tag puts the GitHub release back into draft:
> ```sh
> git tag -d vX.Y.Z && git push origin :refs/tags/vX.Y.Z
> git tag vX.Y.Z && git push origin vX.Y.Z
> gh release edit vX.Y.Z --draft=false
> ```

---

## 2. PHP Binaries Release

Release PHP binaries **separately** from the devctl binary. Do this when:
- A new static PHP version is needed (e.g. PHP 8.5 support added).
- The extension set changes (e.g. new extension added to `build-php.yml`).
- Upstream static-php-cli has meaningful updates worth picking up.

PHP binaries use unique immutable tags such as `php-binaries-20260422.1`. Publishing a new PHP binaries release does not replace older ones; devctl discovers the newest matching release automatically.

**Compile 8.x locally first.** GitHub Actions is a terrible place to iterate on static-php-cli failures. `scripts/php8-build.sh <minor>` is the build that CI runs: it clones static-php-cli (`PHP8_SPC_REF` in `scripts/php8-exts.sh`, now v3), patches it, builds the CLI, FPM, and `xdebug.so`, and fails when a required module is missing, `xdebug.so` does not load, or (Linux) a binary needs a shared library other than glibc, libstdc++, libgcc_s, or zlib. Set `GITHUB_TOKEN` (`GITHUB_TOKEN=$(gh auth token)`): spc reads many sources from api.github.com, and the unauthenticated limit is 60 requests per hour.

```sh
scripts/php8-build.sh 8.6                  # macOS Apple silicon, natively
SPC_DIR=/work/spc OUT_DIR=/work/dist scripts/php8-build.sh 8.6   # Linux: Ubuntu 24.04 x86_64 only
```

Run Linux builds on Ubuntu 24.04 x86_64 (glibc 2.39, the CI runner). A newer distro raises the glibc floor of the binaries. On a Mac, use an Ubuntu 24.04 amd64 chroot in the VMPal "Linux" VM: Rosetta runs it (`/proc/sys/fs/binfmt_misc/rosetta`). Unpack `ubuntu-base-24.04.*-base-amd64.tar.gz` from cdimage.ubuntu.com into `/srv/u2404`, bind-mount `/proc`, `/sys`, `/dev`, `/dev/pts`, and `/media/rosetta` into it (Rosetta needs `/proc/self/exe`), bind-mount the repo, and apt-get install build-essential, git, curl, python3, cmake, pkg-config, autoconf, automake, autopoint, bison, flex, libtool, re2c. spc needs PHP 8.4+: use the devctl `php-8.5-cli-linux-x86_64` release asset as `/usr/local/bin/php`, plus composer.phar.

`scripts/php8-exts.sh` is the build table: PHP patch release per minor, extension list, required modules, and per-minor source overrides. Keep **mysqli**, **sodium**, **spx**, **pcov**, and **opentelemetry** on every minor (the request inspector agent, `php/inspector.php`, gets all its hooks from opentelemetry). swoole is on 8.2–8.5 only (no PHP 8.6 support yet); without swoole a minor gets pdo_pgsql and pdo_sqlite. On 8.6, APCu, phpredis, SPX, and Xdebug come from pinned pre-release sources because no release supports 8.6 yet. Remove each override when its release comes out.

`scripts/patch-spc-for-php8.sh` edits the spc checkout (an external spc registry cannot change core packages): pcov becomes a static extension, a `pcov` package class makes its config.m4 read `PHP_VERSION_ID` (php-config does not exist in-tree), and the SPX class passes `--enable-spx` for the 0.5 branch and strips its global CFLAGS (`-Werror`, `-march=native`, `-std=c11`). `php8-build.sh` also drops spc's `-dead_strip` / `--gc-sections` from `SPC_DEFAULT_LDFLAGS`: with it, the link removes PHP API that only shared extensions call, and `xdebug.so` does not load.

PHP 8.0 is not compiled any more. 8.0.30 is the last 8.0 release and spc v3 builds 8.1+ only. The `carry-80` job copies the 8.0 assets of `php-binaries-20261109.1` into each new release. PHP 7.x still builds with spc 2.3.0 (`build-legacy`).

### 2.1 Choose the PHP binaries tag

Use a unique immutable tag for each PHP binaries release:

```sh
PHP_TAG="php-binaries-$(date +%Y%m%d).1"
```

### 2.2 Create the new tag

```sh
# Point the tag at whatever commit should back the new binaries (usually HEAD of main)
git tag "$PHP_TAG"
git push origin "$PHP_TAG"
```

### 2.3 Publish the GitHub release

Use the `gh` CLI:

```sh
gh release create "$PHP_TAG" \
  --title "PHP Binaries — ${PHP_TAG}" \
  --notes "Updated to static-php-cli main as of $(date +%Y-%m-%d); <describe what changed>"
```

`build-php.yml` fires automatically (the tag starts with `php-binaries`). It builds Linux 7.x plus Linux and macOS 8.1–8.6 in parallel with `scripts/php8-build.sh`, and copies the 8.0 assets (`carry-80`). macOS 7.x is not built. Every 8.x row also builds `xdebug.so` and fails if it does not load into the built CLI and FPM. Linux 8.x rows run spc natively on `ubuntu-24.04` with spc's native gcc toolchain: glibc and libstdc++ link dynamically, everything else statically, and the binaries need the runner's glibc (2.39) or newer. The script logs the highest `GLIBC_` symbol version they need. Do not move the Linux rows to a newer runner without accepting a higher glibc floor. Linux 7.x stays static musl (spc 2.3.0, Alpine) without Xdebug. The job attaches the binaries plus `php-binaries.json`.

If no `build-php.yml` run starts within a few minutes of publishing (this happened for `php-binaries-20261109.1`), start it on the tag. A manual run on a `php-binaries-*` ref uploads to that release and writes the manifest:

```sh
gh workflow run build-php.yml --ref "$PHP_TAG"
```

Before tagging, prove the workflow with a manual run on main (`gh workflow run build-php.yml --ref main`). That run builds every row and uploads nothing. GitHub release downloads sometimes return 504 for minutes. spc retries each download five times. Rerun a row that still fails on 504.

### 2.4 Verify

After the CI run completes, check the release page has the expected assets (minors that failed to build may be absent — check the workflow run):
```
php-7.0-cli-linux-x86_64 / php-7.0-fpm-linux-x86_64
php-7.2-cli-linux-x86_64 / php-7.2-fpm-linux-x86_64
php-7.4-cli-linux-x86_64 / php-7.4-fpm-linux-x86_64
php-8.0-cli-linux-x86_64 / php-8.0-fpm-linux-x86_64 / php-8.0-xdebug-linux-x86_64.so
php-8.0-cli-macos-aarch64 / php-8.0-fpm-macos-aarch64 / php-8.0-xdebug-macos-aarch64.so
php-8.1-cli-linux-x86_64 / php-8.1-fpm-linux-x86_64 / php-8.1-xdebug-linux-x86_64.so
php-8.1-cli-macos-aarch64 / php-8.1-fpm-macos-aarch64 / php-8.1-xdebug-macos-aarch64.so
php-8.2-cli-linux-x86_64 / php-8.2-fpm-linux-x86_64 / php-8.2-xdebug-linux-x86_64.so
php-8.2-cli-macos-aarch64 / php-8.2-fpm-macos-aarch64 / php-8.2-xdebug-macos-aarch64.so
php-8.3-cli-linux-x86_64 / php-8.3-fpm-linux-x86_64 / php-8.3-xdebug-linux-x86_64.so
php-8.3-cli-macos-aarch64 / php-8.3-fpm-macos-aarch64 / php-8.3-xdebug-macos-aarch64.so
php-8.4-cli-linux-x86_64 / php-8.4-fpm-linux-x86_64 / php-8.4-xdebug-linux-x86_64.so
php-8.4-cli-macos-aarch64 / php-8.4-fpm-macos-aarch64 / php-8.4-xdebug-macos-aarch64.so
php-8.5-cli-linux-x86_64 / php-8.5-fpm-linux-x86_64 / php-8.5-xdebug-linux-x86_64.so
php-8.5-cli-macos-aarch64 / php-8.5-fpm-macos-aarch64 / php-8.5-xdebug-macos-aarch64.so
php-8.6-cli-linux-x86_64 / php-8.6-fpm-linux-x86_64 / php-8.6-xdebug-linux-x86_64.so
php-8.6-cli-macos-aarch64 / php-8.6-fpm-macos-aarch64 / php-8.6-xdebug-macos-aarch64.so
php-binaries.json
```

Test that the manifest URL resolves correctly:
```sh
curl -sIL "https://github.com/godismyjudge95/devctl/releases/download/${PHP_TAG}/php-binaries.json" | grep -i "content-length\|location\|HTTP/"
```

---

## 3. Postgres Extensions Release

TimescaleDB, pgvector, and pg_clickhouse ship prebuilt so users need no compiler, cmake, git, or Xcode Command Line Tools. Cut a new release when `postgresVersion`, `timescaledbVersion`, `pgvectorVersion`, or `pgClickhouseVersion` changes.

1. Change the versions in the `env:` block of `build-pg-extensions.yml` and in the Go constants together. `TestPgExtensionsWorkflowVersionsMatch` fails when they differ.
2. Run the workflow by hand first: `gh workflow run build-pg-extensions.yml --ref main`. Each job builds against the vendor PostgreSQL, checks that the libraries link only OS libraries or libraries PostgreSQL ships, and runs `CREATE EXTENSION` for all three in a fresh PostgreSQL. Fix failures before you tag.
3. Tag and publish. Use `--latest=false`, because self-update reads `/releases/latest`:

```sh
PG_EXT_TAG="pg-extensions-$(date +%Y%m%d).1"
git tag "$PG_EXT_TAG" && git push origin "$PG_EXT_TAG"
gh release create "$PG_EXT_TAG" --latest=false \
  --title "Postgres Extensions — ${PG_EXT_TAG}" \
  --notes "PostgreSQL <PG>, TimescaleDB <ver>, pgvector <ver>, pg_clickhouse <ver>"
```

4. When the run attaches the three files, set `pgExtensionsReleaseTag` in `install/pg_extensions_bundle.go` and `PG_EXTENSIONS_TAG` in `scripts/download-artifacts.sh` to the new tag, then ship a devctl release. devctl reinstalls the bundle at the next start because the stamp no longer matches.

Old `pg-extensions-*` releases must stay published. Installed devctl versions download the tag they pin.

---

## Checklist — devctl release

- [ ] Determine semver version
- [ ] Read the full Completed section of `TODO.md` and draft release notes from it
- [ ] Clear all items from the Completed section of `TODO.md`
- [ ] Remove stale backlog items if needed
- [ ] `git add TODO.md CHANGELOG.md && git commit -m "chore: prepare vX.Y.Z release"` (CHANGELOG: `## Unreleased` becomes `## vX.Y.Z — date`)
- [ ] `git tag vX.Y.Z && git push origin main vX.Y.Z`
- [ ] `gh release create vX.Y.Z --title "vX.Y.Z" --notes-file /tmp/release-notes.md` — `release.yml` attaches `devctl-linux-x86_64` and `devctl-macos-aarch64` automatically

## Checklist — PHP binaries release

- [ ] Choose a unique `php-binaries-YYYYMMDD.N` tag
- [ ] `git tag "$PHP_TAG" && git push origin "$PHP_TAG"`
- [ ] `gh release create "$PHP_TAG" --title "PHP Binaries — ${PHP_TAG}" --notes "<what changed>"`
- [ ] Wait for `build-php.yml` to complete
- [ ] Verify binary assets plus `php-binaries.json` are attached (see 2.4)
