<?php

// Smoke test for a built PHP CLI and FPM pair.
//
// Usage: <cli> -n scripts/php-smoke.php <fpm-binary> [xdebug.so]
//
// Starts <fpm-binary> on a temporary Unix socket, sends it one FastCGI
// request for this file with ?probe=1, and checks the JSON it returns. The
// probe uses the extensions that devctl sites depend on. With xdebug.so, FPM
// loads it too, and the probe must see it.

declare(strict_types=1);

if (($_GET['probe'] ?? null) === '1') {
    header('Content-Type: application/json');
    echo json_encode(probe(), JSON_THROW_ON_ERROR);
    return;
}

function probe(): array
{
    $db = new PDO('sqlite::memory:');
    $db->exec('CREATE TABLE t (v TEXT)');
    $db->prepare('INSERT INTO t VALUES (?)')->execute(['ok']);

    $img = new Imagick();
    $img->newImage(2, 2, new ImagickPixel('red'));
    $img->setImageFormat('png');

    $key = sodium_crypto_secretbox_keygen();
    $nonce = random_bytes(SODIUM_CRYPTO_SECRETBOX_NONCEBYTES);
    $box = sodium_crypto_secretbox('ok', $nonce, $key);

    return [
        'sapi' => PHP_SAPI,
        'version' => PHP_VERSION,
        'sqlite' => $db->query('SELECT v FROM t')->fetchColumn(),
        'intl' => (new NumberFormatter('de_DE', NumberFormatter::DECIMAL))->format(1234.5),
        'imagick' => strlen($img->getImageBlob()) > 0,
        'sodium' => sodium_crypto_secretbox_open($box, $nonce, $key),
        'gd' => function_exists('imagecreatetruecolor'),
        'opcache' => function_exists('opcache_get_status'),
        'opentelemetry' => function_exists('OpenTelemetry\Instrumentation\hook'),
        'xdebug' => extension_loaded('xdebug'),
    ];
}

function fail(string $msg): never
{
    fwrite(STDERR, "php-smoke: {$msg}\n");
    exit(1);
}

function fcgi_record(int $type, string $content): string
{
    return pack('CCnnCx', 1, $type, 1, strlen($content), 0) . $content;
}

function fcgi_params(array $params): string
{
    $out = '';
    foreach ($params as $k => $v) {
        $out .= chr(strlen($k)) . (strlen($v) < 128 ? chr(strlen($v)) : pack('N', strlen($v) | 0x80000000)) . $k . $v;
    }
    return $out;
}

// c-ares ignores macOS scoped resolvers (/etc/resolver/test -> devctl DNS),
// so curl to https://*.test would ask the network's DNS and can reach another
// machine. libcurl must use the system resolver on macOS.
if (PHP_OS_FAMILY === 'Darwin' && (curl_version()['ares'] ?? '') !== '') {
    fail('libcurl uses c-ares on macOS; *.test would not resolve through /etc/resolver');
}

[$_, $fpm, $xdebug] = $argv + [null, null, null];
if ($fpm === null || !is_executable($fpm)) {
    fail('usage: php -n php-smoke.php <fpm-binary> [xdebug.so]');
}

$dir = sys_get_temp_dir() . '/php-smoke-' . getmypid();
@mkdir($dir);
$sock = "{$dir}/fpm.sock";
$ini = $xdebug ? "zend_extension={$xdebug}\n" : '';
file_put_contents("{$dir}/php.ini", $ini);
file_put_contents("{$dir}/fpm.conf", <<<CONF
[global]
error_log = {$dir}/fpm.log
daemonize = no
[www]
listen = {$sock}
pm = static
pm.max_children = 1
catch_workers_output = yes
CONF);

$proc = proc_open([$fpm, '-R', '-n', '-c', "{$dir}/php.ini", '-y', "{$dir}/fpm.conf"], [], $pipes);
try {
    for ($i = 0; $i < 100 && !file_exists($sock); $i++) {
        usleep(100_000);
    }
    $conn = @stream_socket_client("unix://{$sock}", $errno, $errstr, 5);
    if ($conn === false) {
        fail("fpm did not listen on {$sock}: {$errstr}\n" . @file_get_contents("{$dir}/fpm.log"));
    }
    $script = realpath(__FILE__);
    $params = fcgi_params([
        'GATEWAY_INTERFACE' => 'CGI/1.1',
        'REQUEST_METHOD' => 'GET',
        'SCRIPT_FILENAME' => $script,
        'SCRIPT_NAME' => '/php-smoke.php',
        'QUERY_STRING' => 'probe=1',
        'REQUEST_URI' => '/php-smoke.php?probe=1',
        'SERVER_PROTOCOL' => 'HTTP/1.1',
        'SERVER_NAME' => 'localhost',
    ]);
    fwrite($conn, fcgi_record(1, pack('nCx5', 1, 0)) . fcgi_record(4, $params) . fcgi_record(4, '') . fcgi_record(5, ''));
    stream_set_timeout($conn, 30);
    $stdout = '';
    while (strlen($header = fread($conn, 8)) === 8) {
        $h = unpack('Cversion/Ctype/nid/nlen/Cpad/Cres', $header);
        $body = $h['len'] > 0 ? stream_get_contents($conn, $h['len']) : '';
        if ($h['pad'] > 0) {
            fread($conn, $h['pad']);
        }
        if ($h['type'] === 6) {
            $stdout .= $body;
        } elseif ($h['type'] === 7 && $body !== '') {
            fwrite(STDERR, $body);
        } elseif ($h['type'] === 3) {
            break;
        }
    }
    fclose($conn);
} finally {
    proc_terminate($proc);
    proc_close($proc);
}

[$headers, $json] = explode("\r\n\r\n", $stdout, 2) + ['', ''];
$got = json_decode($json, true);
if (!is_array($got)) {
    fail("fpm answered no JSON:\n{$stdout}\n" . @file_get_contents("{$dir}/fpm.log"));
}
$want = [
    'sapi' => 'fpm-fcgi',
    'version' => PHP_VERSION,
    'sqlite' => 'ok',
    'intl' => '1.234,5',
    'imagick' => true,
    'sodium' => 'ok',
    'gd' => true,
    'opcache' => true,
    'opentelemetry' => true,
    'xdebug' => $xdebug !== null,
];
foreach ($want as $k => $v) {
    if (($got[$k] ?? null) !== $v) {
        fail("{$k}: got " . json_encode($got[$k] ?? null) . ', want ' . json_encode($v));
    }
}
echo 'php-smoke: OK ' . json_encode($got) . "\n";
