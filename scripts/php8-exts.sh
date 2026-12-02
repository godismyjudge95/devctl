#!/usr/bin/env bash
# PHP 8.x build table for static-php-cli v3: the spc release, the PHP patch
# release per minor, the extension list, and the modules a build must load.
# Sourced by scripts/php8-build.sh. Run it directly to check the table.
#
# swoole needs PHP 8.2+ and does not support PHP 8.6 yet. Without swoole, a
# minor also compiles pdo_pgsql and pdo_sqlite. With swoole it cannot: the
# swoole pgsql/sqlite hooks provide those PDO drivers, and spc refuses both.
#
# opentelemetry must stay on every minor: the request inspector agent
# (php/inspector.php) gets all its hooks from it.

PHP8_SPC_REF=3.0.0
PHP8_MINORS="8.1 8.2 8.3 8.4 8.5 8.6"

php8_patch_for() {
  case "${1:?php8_patch_for: minor required}" in
    8.1) echo 8.1.34 ;;
    8.2) echo 8.2.36 ;;
    8.3) echo 8.3.37 ;;
    8.4) echo 8.4.28 ;;
    8.5) echo 8.5.13 ;;
    8.6) echo 8.6.0 ;;
    *)
      echo "php8_patch_for: unsupported PHP minor: $1" >&2
      return 1
      ;;
  esac
}

php8_has_swoole() {
  case "$1" in
    8.[2-5]) return 0 ;;
    *) return 1 ;;
  esac
}

php8_exts_for() {
  local minor="${1:?php8_exts_for: minor required}"
  php8_patch_for "$minor" >/dev/null || return 1
  local base="apcu,bcmath,brotli,bz2,calendar,ctype,curl,dba,dom,event,exif,ffi,fileinfo,filter,ftp,gd,gmp,iconv,imagick,intl,ldap,libxml,mbregex,mbstring,mysqli,mysqlnd,opcache,openssl,opentelemetry,pcntl,pcov,pdo,pdo_mysql,pgsql,phar,posix,protobuf,readline,redis,session,shmop,simplexml,soap,sockets,sodium,spx,sqlite3,sysvmsg,sysvsem,sysvshm,tokenizer,xml,xmlreader,xmlwriter,xsl,xz,zip,zlib,zstd"
  if php8_has_swoole "$minor"; then
    echo "${base},swoole,swoole-hook-mysql,swoole-hook-pgsql,swoole-hook-sqlite"
  else
    echo "${base},pdo_pgsql,pdo_sqlite"
  fi
}

# Sources that replace spc's default for a minor, as "artifact url" lines.
# On PHP 8.6, the newest releases of these do not compile:
#   APCu 5.1.28: master has the 8.6 fixes (its 5.1.29 release was reverted).
#   phpredis 6.3.0: 6.4.0RC2 adds 8.6 to its CI.
#   SPX 0.4.22: the v0.5 branch accepts the 8.6 module API (PR 353).
#   Xdebug 3.5.3: config.m4 rejects 8.6. Master (3.6-dev) builds 8.6 in CI.
# Remove a line when a release with 8.6 support comes out.
# PHP 8.1 (no more upstream fixes) does not compile against OpenSSL 4, which
# spc v3 uses. 8.1 gets OpenSSL 3.5 LTS.
php8_source_overrides() {
  case "${1:?php8_source_overrides: minor required}" in
    8.1)
      echo "openssl https://github.com/openssl/openssl/releases/download/openssl-3.5.10/openssl-3.5.10.tar.gz"
      ;;
    8.6)
      echo "ext-apcu https://github.com/krakjoe/apcu/archive/5f76aa6322da038885e4eeb2b59f9708a4266206.tar.gz"
      echo "ext-redis https://pecl.php.net/get/redis-6.4.0RC2.tgz"
      echo "ext-spx https://github.com/NoiseByNorthwest/php-spx/archive/ef1155c0daffd99ebc4ef596633b0d7d699f9e12.tar.gz"
      echo "ext-xdebug https://github.com/xdebug/xdebug/archive/61a5212380bbd6f4f173ac4b869ba43fc8f5168f.tar.gz"
      ;;
  esac
}

# Modules `php -m` must list for a minor (compared case-insensitively).
php8_required_modules() {
  local minor="${1:?php8_required_modules: minor required}"
  local mods="mysqli sodium spx ffi openssl intl imagick redis pcov opentelemetry pdo_mysql"
  if php8_has_swoole "$minor"; then
    echo "$mods swoole"
  else
    echo "$mods pdo_pgsql pdo_sqlite"
  fi
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  set -euo pipefail
  for m in $PHP8_MINORS; do
    list=",$(php8_exts_for "$m"),"
    for want in $(php8_required_modules "$m"); do
      case "$list" in
        *",$want,"*) ;;
        *)
          echo "php8-exts: $m builds without required module $want" >&2
          exit 1
          ;;
      esac
    done
  done
  echo "OK: every minor in '$PHP8_MINORS' builds its required modules"
fi
