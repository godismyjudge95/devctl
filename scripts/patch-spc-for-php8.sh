#!/usr/bin/env bash
# Patch a static-php-cli v3 checkout (cwd or $1) for the devctl PHP 8.x set.
# Idempotent. An external registry cannot change core packages, so the edits
# go into the checkout.
#
# Run it before `composer install`: the composer classmap must see the classes
# this script adds.
#
# pcov: spc builds it shared-only, like xdebug. devctl ships it in the binary
# (pcov.enabled defaults to 0), so allow a static build. Its config.m4 asks
# php-config for the PHP version. php-config exists only for phpize builds,
# so in-tree it gets no version and compiles the PHP 7.4 cfg. It also sets
# PHP_VERSION, which swoole's configure reads. Use PHP_VERSION_ID instead.

set -euo pipefail

SPC_DIR="${1:-.}"

cat >"${SPC_DIR}/src/Package/Extension/pcov.php" <<'PHP'
<?php

declare(strict_types=1);

namespace Package\Extension;

use Package\Target\php;
use StaticPHP\Attribute\Package\BeforeStage;
use StaticPHP\Attribute\Package\Extension;
use StaticPHP\Attribute\PatchDescription;
use StaticPHP\Package\PhpExtensionPackage;
use StaticPHP\Util\FileSystem;

#[Extension('pcov')]
class pcov extends PhpExtensionPackage
{
    #[BeforeStage('php', [php::class, 'buildconfForUnix'], 'ext-pcov')]
    #[PatchDescription('devctl: read the PHP version from PHP_VERSION_ID for an in-tree build')]
    public function patchBeforeBuildconf(): bool
    {
        $m4 = "{$this->getBuildDir()}/config.m4";
        FileSystem::replaceFileStr($m4, 'PHP_VERSION=$($PHP_CONFIG --vernum)', 'PCOV_PHP_VERNUM=$PHP_VERSION_ID');
        FileSystem::replaceFileStr($m4, 'test $PHP_VERSION ', 'test $PCOV_PHP_VERNUM ');
        return true;
    }
}
PHP
echo "pcov in-tree config.m4: class written"

python3 - "$SPC_DIR" <<'PY'
from pathlib import Path
import sys

root = Path(sys.argv[1])

def replace_once(rel, label, old, new):
    path = root / rel
    text = path.read_text()
    if new in text:
        print(f"{label}: already applied")
        return
    if text.count(old) != 1:
        raise SystemExit(f"patch-spc-for-php8: {label}: expected text not found once in {rel}")
    path.write_text(text.replace(old, new, 1))
    print(f"{label}: applied")

replace_once(
    "config/pkg/ext/ext-pcov.yml",
    "pcov static",
    "    build-static: false\n",
    "    build-static: true\n",
)

# The PHP 8.1 security backport changes zend_vm_def.h and ships the matching
# zend_vm_execute.h, so the generated VM files are already right. But
# zend_vm_opcodes.{c,h} stay older than zend_vm_def.h, so make runs the 8.1
# zend_vm_gen.php with the host PHP. Host PHP 8.5 defines a ZEND_VM_KIND
# constant, and the 8.1 generator then writes an empty ZEND_VM_KIND. Mark the
# generated files as current.
replace_once(
    "src/StaticPHP/Util/SourcePatcher.php",
    "php-src backport keeps generated VM",
    '            self::patchFile("php-src-patches/{$security_backport}", $php_package->getSourceDir());\n',
    '            self::patchFile("php-src-patches/{$security_backport}", $php_package->getSourceDir());\n'
    "            foreach (['zend_vm_execute.h', 'zend_vm_handlers.h', 'zend_vm_opcodes.c', 'zend_vm_opcodes.h'] as $vm_file) {\n"
    '                touch("{$php_package->getSourceDir()}/Zend/{$vm_file}");\n'
    "            }\n",
)

# swoole depends on c-ares, and spc then builds libcurl with it. c-ares
# ignores the macOS scoped resolvers (/etc/resolver/test), so curl to
# https://*.test would skip devctl DNS. On macOS, keep the system resolver.
replace_once(
    "src/Package/Target/curl.php",
    "curl without c-ares on macOS",
    "            ->optionalPackage('libcares', '-DENABLE_ARES=ON')\n",
    "            ->optionalPackage('libcares', PHP_OS_FAMILY === 'Darwin' ? '-DENABLE_ARES=OFF' : '-DENABLE_ARES=ON')\n",
)

# SPX 0.4 declares PHP_ARG_ENABLE(SPX), the 0.5 branch (PHP 8.6) declares
# PHP_ARG_ENABLE(spx). configure ignores the other spelling and skips SPX.
replace_once(
    "src/Package/Extension/spx.php",
    "spx configure name",
    "        $arg = '--enable-SPX' . ($shared ? '=shared' : '');\n",
    "        $name = str_contains((string) file_get_contents(\"{$this->getBuildDir()}/config.m4\"), 'PHP_ARG_ENABLE(spx,') ? 'spx' : 'SPX';\n"
    "        $arg = \"--enable-{$name}\" . ($shared ? '=shared' : '');\n",
)

# spc strips the SPX 0.4 CFLAGS line, which in a static build applies to all
# of PHP. The 0.5 branch spreads its flags over several lines. Strip those
# too: -Werror fails other extensions on warnings, -march=native ties the
# binary to the build CPU, and -std=c11 drops the GNU typeof PHP 8.6 uses.
replace_once(
    "src/Package/Extension/spx.php",
    "spx 0.5 CFLAGS",
    "            'CFLAGS=\"$CFLAGS -pthread\"'\n        );\n",
    "            'CFLAGS=\"$CFLAGS -pthread\"'\n        );\n"
    "        FileSystem::replaceFileStr(\n"
    "            \"{$this->getBuildDir()}/config.m4\",\n"
    "            [\n"
    "                'CFLAGS=\"$CFLAGS -Werror -Wall -Wno-unused-parameter -Wno-sign-compare -Wno-attributes -O3 -pthread\"',\n"
    "                'CFLAGS=\"$CFLAGS -Wextra\"',\n"
    "                'CFLAGS=\"$CFLAGS -march=native\"',\n"
    "                'CFLAGS=\"$CFLAGS -std=c11\"',\n"
    "                'CFLAGS=\"$CFLAGS -std=gnu90\"',\n"
    "            ],\n"
    "            ['CFLAGS=\"$CFLAGS -pthread\"', ':', ':', ':', ':'],\n"
    "        );\n",
)
PY
