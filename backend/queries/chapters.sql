-- name: ListGrades :many
SELECT * FROM grades ORDER BY sort_order;

-- name: LockContentWrites :exec
SELECT pg_advisory_xact_lock(hashtext('mathsmp.chapters'));

-- name: ListChaptersAdmin :many
-- status: active (default) | published | draft | archived
SELECT * FROM chapters
WHERE (sqlc.narg(grade_id)::smallint IS NULL OR grade_id = sqlc.narg(grade_id))
  AND (sqlc.narg(search)::text IS NULL OR title ILIKE '%' || sqlc.narg(search) || '%')
  AND CASE sqlc.arg(status)::text
        WHEN 'archived'  THEN archived_at IS NOT NULL
        WHEN 'published' THEN archived_at IS NULL AND is_published
        WHEN 'draft'     THEN archived_at IS NULL AND NOT is_published
        ELSE archived_at IS NULL
      END
ORDER BY grade_id, sort_order, created_at;

-- name: CountSubchaptersByChapter :many
SELECT chapter_id, count(*) AS total, count(*) FILTER (WHERE is_published) AS published
FROM subchapters
WHERE chapter_id = ANY(sqlc.arg(chapter_ids)::uuid[]) AND archived_at IS NULL
GROUP BY chapter_id;

-- name: GetChapterByID :one
SELECT * FROM chapters WHERE id = $1;

-- name: CreateChapter :one
INSERT INTO chapters (grade_id, title, description_md, sort_order, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateChapter :one
UPDATE chapters SET grade_id = $2, title = $3, description_md = $4, sort_order = $5
WHERE id = $1
RETURNING *;

-- name: SetChapterPublished :one
UPDATE chapters SET is_published = $2 WHERE id = $1 AND archived_at IS NULL RETURNING *;

-- name: ArchiveChapter :execrows
UPDATE chapters SET archived_at = now(), is_published = FALSE WHERE id = $1 AND archived_at IS NULL;

-- name: RestoreChapter :execrows
UPDATE chapters SET archived_at = NULL, sort_order = $2 WHERE id = $1 AND archived_at IS NOT NULL;

-- name: UpdateChapterSortOrder :exec
UPDATE chapters SET sort_order = $2 WHERE id = $1;

-- name: MaxChapterSortOrder :one
SELECT COALESCE(MAX(sort_order), 0)::int FROM chapters WHERE grade_id = $1 AND archived_at IS NULL;

-- name: ListActiveChapterIDsByGrade :many
SELECT id FROM chapters WHERE grade_id = $1 AND archived_at IS NULL ORDER BY sort_order;
