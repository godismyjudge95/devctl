-- +goose Up
-- An empty default_php_version means the newest installed PHP version. The
-- seeded '8.3' was never read, so it becomes empty.
UPDATE settings SET value = '' WHERE key = 'default_php_version' AND value = '8.3';

-- +goose Down
UPDATE settings SET value = '8.3' WHERE key = 'default_php_version' AND value = '';
