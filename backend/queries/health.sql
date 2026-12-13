-- Query contoh untuk memastikan pipeline sqlc berjalan.
-- Query fitur ditambahkan di file terpisah per domain (users.sql, chapters.sql, ...).

-- name: Ping :one
SELECT 1::int AS ok;
