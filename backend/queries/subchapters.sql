-- name: ListSubchaptersAdmin :many
-- status: active (default) | published | draft | archived
SELECT sqlc.embed(s), c.title AS chapter_title, c.grade_id
FROM subchapters s
JOIN chapters c ON c.id = s.chapter_id
WHERE (sqlc.narg(chapter_id)::uuid IS NULL OR s.chapter_id = sqlc.narg(chapter_id))
  AND (sqlc.narg(grade_id)::smallint IS NULL OR c.grade_id = sqlc.narg(grade_id))
  AND (sqlc.narg(search)::text IS NULL OR s.title ILIKE '%' || sqlc.narg(search) || '%')
  AND CASE sqlc.arg(status)::text
        WHEN 'archived'  THEN s.archived_at IS NOT NULL
        WHEN 'published' THEN s.archived_at IS NULL AND s.is_published
        WHEN 'draft'     THEN s.archived_at IS NULL AND NOT s.is_published
        ELSE s.archived_at IS NULL
      END
ORDER BY c.grade_id, c.sort_order, s.sort_order, s.created_at;

-- name: GetSubchapterByID :one
SELECT sqlc.embed(s), c.title AS chapter_title, c.grade_id,
       c.is_published AS chapter_published, c.archived_at AS chapter_archived_at
FROM subchapters s
JOIN chapters c ON c.id = s.chapter_id
WHERE s.id = $1;

-- name: CreateSubchapter :one
-- NULL pada pengaturan latihan = default DB.
INSERT INTO subchapters (chapter_id, title, sort_order, summary_md, youtube_video_id, created_by, is_premium,
                         practice_time_limit_minutes, reveal_answers)
VALUES (sqlc.arg(chapter_id), sqlc.arg(title), sqlc.arg(sort_order), sqlc.arg(summary_md),
        sqlc.narg(youtube_video_id), sqlc.narg(created_by), sqlc.arg(is_premium),
        COALESCE(sqlc.narg(time_limit_minutes)::smallint, 0), COALESCE(sqlc.narg(reveal_answers)::boolean, TRUE))
RETURNING id;

-- name: UpdateSubchapter :exec
UPDATE subchapters
SET chapter_id = $2, title = $3, sort_order = $4, summary_md = $5, youtube_video_id = $6, is_premium = $7,
    practice_time_limit_minutes = $8, reveal_answers = $9
WHERE id = $1;

-- name: SetSubchapterPublished :execrows
UPDATE subchapters SET is_published = $2 WHERE id = $1 AND archived_at IS NULL;

-- name: ArchiveSubchapter :execrows
UPDATE subchapters SET archived_at = now(), is_published = FALSE WHERE id = $1 AND archived_at IS NULL;

-- name: RestoreSubchapter :execrows
UPDATE subchapters SET archived_at = NULL, sort_order = $2 WHERE id = $1 AND archived_at IS NOT NULL;

-- name: UpdateSubchapterSortOrder :exec
UPDATE subchapters SET sort_order = $2 WHERE id = $1;

-- name: MaxSubchapterSortOrder :one
SELECT COALESCE(MAX(sort_order), 0)::int FROM subchapters WHERE chapter_id = $1 AND archived_at IS NULL;

-- name: ListActiveSubchapterIDsByChapter :many
SELECT id FROM subchapters WHERE chapter_id = $1 AND archived_at IS NULL ORDER BY sort_order;
