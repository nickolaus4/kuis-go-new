-- name: CreateMediaAsset :one
INSERT INTO media_assets (storage_key, original_filename, mime_type, size_bytes, width, height, sha256, uploaded_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetMediaAsset :one
SELECT * FROM media_assets WHERE id = $1;
