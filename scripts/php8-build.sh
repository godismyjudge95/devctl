#!/usr/bin/env bash
# Build one PHP 8.x minor (CLI, FPM, shared xdebug.so) with static-php-cli v3,
# check the result, and write the release assets plus a metadata JSON.
#
# The same script runs in CI (.github/workflows/build-php.yml) and locally:
#   - macOS: on Apple silicon, natively.
#   - Linux: on Ubuntu 24.04 x86_64 (glibc 2.39), the CI runner image. A newer
#     distro raises the glibc floor of the binaries. See the create-release
#     skill for the VMPal x86_64 chroot.
#
# Usage: scripts/php8-build.sh <minor>
#   SPC_DIR  static-php-cli checkout (default: .spc-v3/<minor> in the repo
#            root). Use one per minor: spc builds each library once per
#            checkout, and a minor may override a library (8.1: OpenSSL 3).
#   OUT_DIR  where assets and <minor>-<platform>.json go (default: $SPC_DIR/dist)
#
# Needs git, php >= 8.4 (mbstring, zlib, curl, openssl), composer, and the
# build tools that `spc doctor` lists. Set GITHUB_TOKEN: spc reads many
# sources from api.github.com.

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=php8-exts.sh
source "${ROOT}/scripts/php8-exts.sh"

MINOR="${1:?usage: php8-build.sh <minor>}"
PATCH="$(php8_patch_for "$MINOR")"
EXTS="$(php8_exts_for "$MINOR")"
SPC_DIR="${SPC_DIR:-${ROOT}/.spc-v3/${MINOR}}"
OUT_DIR="${OUT_DIR:-${SPC_DIR}/dist}"

# SPC_DEFAULT_LDFLAGS is spc's config/env.ini default minus the dead-code
# strip (-dead_strip, --gc-sections). With it, the PHP link drops every PHP
# API function that PHP itself does not call (on 8.6: php_combined_lcg,
# zend_eval_string, ...), and xdebug.so then fails to load.
case "$(uname -s)-$(uname -m)" in
  Darwin-arm64)
    PLATFORM=macos-aarch64
    export SPC_DEFAULT_LDFLAGS=""
    ;;
  Linux-x86_64)
    PLATFORM=linux-x86_64
    # Native gcc: glibc and libstdc++ link dynamically, everything else
    # statically, so the binaries can dlopen xdebug.so.
    export SPC_TOOLCHAIN='StaticPHP\Toolchain\GccNativeToolchain'
    export SPC_TARGET=x86_64-linux-gnu
    export SPC_DEFAULT_LDFLAGS="-Wl,-z,relro -Wl,--as-needed -Wl,-z,now -Wl,-z,noexecstack"
    ;;
  *)
    echo "php8-build: unsupported host $(uname -s)-$(uname -m)" >&2
    exit 2
    ;;
esac

# Not `git clone`: CI restores the download cache into $SPC_DIR/downloads
# first, and clone refuses a directory that is not empty.
if [[ ! -d "${SPC_DIR}/.git" ]]; then
  git init --quiet "$SPC_DIR"
  git -C "$SPC_DIR" fetch --quiet --depth 1 \
    https://github.com/crazywhalecc/static-php-cli.git \
    "refs/tags/${PHP8_SPC_REF}:refs/tags/${PHP8_SPC_REF}"
  git -C "$SPC_DIR" checkout --quiet "$PHP8_SPC_REF"
fi
got="$(git -C "$SPC_DIR" describe --tags --exact-match 2>/dev/null || true)"
if [[ "$got" != "$PHP8_SPC_REF" ]]; then
  echo "php8-build: ${SPC_DIR} is at '${got:-unknown}', want ${PHP8_SPC_REF}" >&2
  exit 1
fi

cd "$SPC_DIR"
bash "${ROOT}/scripts/patch-spc-for-php8.sh" .
composer install --no-dev --classmap-authoritative --no-interaction --prefer-dist --no-plugins --quiet
./bin/spc doctor --auto-fix

IGNORE_CACHE=php-src
DL_ARGS=()
while read -r artifact url; do
  [[ -n "$artifact" ]] || continue
  DL_ARGS+=("--dl-custom-url=${artifact}:${url}")
  IGNORE_CACHE+=",${artifact}"
done < <(php8_source_overrides "$MINOR")

./bin/spc build:php "$EXTS" \
  --build-cli \
  --build-fpm \
  --build-shared=xdebug \
  --dl-with-php="$PATCH" \
  --dl-ignore-cache="$IGNORE_CACHE" \
  --dl-parallel=8 \
  --dl-retry=5 \
  ${DL_ARGS[@]+"${DL_ARGS[@]}"}

mkdir -p "$OUT_DIR"
CLI="${OUT_DIR}/php-${MINOR}-cli-${PLATFORM}"
FPM="${OUT_DIR}/php-${MINOR}-fpm-${PLATFORM}"
XDEBUG_NAME="php-${MINOR}-xdebug-${PLATFORM}.so"
XDEBUG="${OUT_DIR}/${XDEBUG_NAME}"
cp buildroot/bin/php "$CLI"
cp buildroot/bin/php-fpm "$FPM"
cp buildroot/modules/xdebug.so "$XDEBUG"
chmod 755 "$CLI" "$FPM"

GOT="$("$CLI" -n -r 'echo PHP_VERSION;')"
if [[ "$GOT" != "$PATCH" ]]; then
  echo "php8-build: built PHP ${GOT}, want ${PATCH}" >&2
  exit 1
fi

# Capture first: with pipefail, grep -q exiting early gives php SIGPIPE.
for bin in "$CLI" "$FPM"; do
  MODS="$("$bin" -n -m)"
  for want in $(php8_required_modules "$MINOR"); do
    # php -m prints canonical names (SPX, FFI); compare case-insensitively.
    if ! grep -ixq "$want" <<<"$MODS"; then
      echo "php8-build: $bin is missing extension $want" >&2
      echo "$MODS" >&2
      exit 1
    fi
  done
  XMODS="$("$bin" -n -d zend_extension="$XDEBUG" -m)"
  if ! grep -ixq xdebug <<<"$XMODS"; then
    echo "php8-build: xdebug.so does not load into $bin" >&2
    "$bin" -n -d zend_extension="$XDEBUG" -v >&2
    exit 1
  fi
done

"$CLI" -n "${ROOT}/scripts/php-smoke.php" "$FPM" "$XDEBUG"

if [[ "$PLATFORM" == linux-x86_64 ]]; then
  # Only glibc, libstdc++, libgcc_s, and zlib may load at run time. They are
  # on every Ubuntu and Debian install. Anything else is a build-host leak.
  for f in "$CLI" "$FPM" "$XDEBUG"; do
    NEEDED="$(readelf -d "$f" | sed -n 's/.*(NEEDED).*\[\(.*\)\]/\1/p')"
    BAD="$(grep -Ev '^(libc|libm|libdl|libpthread|librt|libresolv|libutil|libstdc\+\+|libgcc_s|libz)\.so\.[0-9]+$|^ld-linux-x86-64\.so\.2$' <<<"$NEEDED" || true)"
    if [[ -n "$BAD" ]]; then
      echo "php8-build: unexpected shared library in $f: $BAD" >&2
      exit 1
    fi
  done
  echo "php8-build: needs $(objdump -T "$CLI" "$FPM" "$XDEBUG" | grep -o 'GLIBC_[0-9.]*' | sort -uV | tail -1)"
fi

cat >"${OUT_DIR}/${MINOR}-${PLATFORM}.json" <<EOF
{
  "minor": "${MINOR}",
  "patch": "${GOT}",
  "platform": "${PLATFORM}",
  "cli": "php-${MINOR}-cli-${PLATFORM}",
  "fpm": "php-${MINOR}-fpm-${PLATFORM}",
  "xdebug": "${XDEBUG_NAME}"
}
EOF
echo "php8-build: OK PHP ${GOT} ${PLATFORM} -> ${OUT_DIR}"
