-- name: ListQuestionsAdmin :many
-- status: active (default) | published | draft | archived
-- ponytail: total via window function; halaman di luar jangkauan tidak membawa total. Pisahkan COUNT bila perlu.
SELECT sqlc.embed(q), s.title AS subchapter_title, s.chapter_id, c.title AS chapter_title, c.grade_id, count(*) OVER () AS total
FROM questions q
JOIN subchapters s ON s.id = q.subchapter_id
JOIN chapters c ON c.id = s.chapter_id
WHERE (sqlc.narg(grade_id)::smallint IS NULL OR c.grade_id = sqlc.narg(grade_id))
  AND (sqlc.narg(chapter_id)::uuid IS NULL OR s.chapter_id = sqlc.narg(chapter_id))
  AND (sqlc.narg(subchapter_id)::uuid IS NULL OR q.subchapter_id = sqlc.narg(subchapter_id))
  AND (sqlc.narg(difficulty)::text IS NULL OR q.difficulty = sqlc.narg(difficulty))
  AND (sqlc.narg(search)::text IS NULL OR q.question_md ILIKE '%' || sqlc.narg(search) || '%')
  AND CASE sqlc.arg(status)::text
        WHEN 'archived'  THEN q.archived_at IS NOT NULL
        WHEN 'published' THEN q.archived_at IS NULL AND q.is_published
        WHEN 'draft'     THEN q.archived_at IS NULL AND NOT q.is_published
        ELSE q.archived_at IS NULL
      END
ORDER BY c.grade_id, c.sort_order, s.sort_order, q.sort_order, q.created_at, q.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: GetQuestionByID :one
SELECT * FROM questions WHERE id = $1;

-- name: ListOptionsByQuestion :many
SELECT * FROM question_options WHERE question_id = $1 ORDER BY position;

-- name: CreateQuestion :one
INSERT INTO questions (subchapter_id, difficulty, question_md, image_asset_id, explanation_md, explanation_youtube_id, sort_order, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: UpdateQuestion :one
UPDATE questions
SET subchapter_id = $2, difficulty = $3, question_md = $4, image_asset_id = $5,
    explanation_md = $6, explanation_youtube_id = $7, sort_order = $8
WHERE id = $1
RETURNING *;

-- name: SetQuestionPublished :one
UPDATE questions SET is_published = $2 WHERE id = $1 AND archived_at IS NULL RETURNING *;

-- name: ArchiveQuestion :execrows
UPDATE questions SET archived_at = now(), is_published = FALSE WHERE id = $1 AND archived_at IS NULL;

-- name: RestoreQuestion :execrows
UPDATE questions SET archived_at = NULL WHERE id = $1 AND archived_at IS NOT NULL;

-- name: InsertOption :one
INSERT INTO question_options (question_id, position, content_md, is_correct)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateOption :execrows
UPDATE question_options SET position = $3, content_md = $4, is_correct = $5
WHERE id = $1 AND question_id = $2;

-- name: ClearCorrectFlags :exec
UPDATE question_options SET is_correct = FALSE WHERE question_id = $1 AND is_correct;

-- name: DeleteOption :execrows
DELETE FROM question_options WHERE id = $1 AND question_id = $2;

-- name: CountQuestionsBySubchapter :many
SELECT subchapter_id,
       difficulty,
       count(*) AS total,
       count(*) FILTER (WHERE is_published) AS published
FROM questions
WHERE subchapter_id = ANY(sqlc.arg(subsubchapter_ids)::uuid[]) AND archived_at IS NULL
GROUP BY subchapter_id, difficulty;
