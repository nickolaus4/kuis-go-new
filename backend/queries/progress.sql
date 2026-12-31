-- name: UpsertChapterProgress :exec
INSERT INTO user_chapter_progress
  (user_id, chapter_id, best_score, last_score, attempts_count, total_correct, total_answered, accuracy_pct, last_attempt_at)
VALUES (sqlc.arg(user_id), sqlc.arg(chapter_id), sqlc.arg(score)::smallint, sqlc.arg(score)::smallint, 1,
        sqlc.arg(correct)::int, sqlc.arg(total)::int,
        round(sqlc.arg(correct)::int * 100.0 / sqlc.arg(total)::int, 2), sqlc.arg(attempted_at))
ON CONFLICT (user_id, chapter_id) DO UPDATE SET
  best_score      = GREATEST(user_chapter_progress.best_score, EXCLUDED.best_score),
  last_score      = EXCLUDED.last_score,
  attempts_count  = user_chapter_progress.attempts_count + 1,
  total_correct   = user_chapter_progress.total_correct + EXCLUDED.total_correct,
  total_answered  = user_chapter_progress.total_answered + EXCLUDED.total_answered,
  accuracy_pct    = round((user_chapter_progress.total_correct + EXCLUDED.total_correct) * 100.0
                          / (user_chapter_progress.total_answered + EXCLUDED.total_answered), 2),
  last_attempt_at = EXCLUDED.last_attempt_at,
  updated_at      = now();

-- name: GetChapterProgress :one
SELECT best_score, last_score, attempts_count, accuracy_pct::float8 AS accuracy_pct
FROM user_chapter_progress WHERE user_id = $1 AND chapter_id = $2;

-- name: ListProgressForUser :many
SELECT p.chapter_id, c.title, c.grade_id, p.best_score, p.last_score, p.accuracy_pct::float8 AS accuracy_pct,
       p.attempts_count, p.total_correct, p.total_answered, p.last_attempt_at
FROM user_chapter_progress p
JOIN chapters c ON c.id = p.chapter_id AND c.is_published AND c.archived_at IS NULL
WHERE p.user_id = $1
ORDER BY c.grade_id, c.sort_order, c.id;

-- name: ListNotStartedChapters :many
SELECT c.id, c.title FROM chapters c
WHERE c.grade_id = sqlc.arg(grade_id) AND c.is_published AND c.archived_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM user_chapter_progress p WHERE p.chapter_id = c.id AND p.user_id = sqlc.arg(user_id))
ORDER BY c.sort_order, c.id;

-- name: ListSubmittedAttempts :many
SELECT sqlc.embed(a), c.title AS chapter_title, count(*) OVER () AS total
FROM quiz_attempts a
JOIN chapters c ON c.id = a.chapter_id AND c.is_published AND c.archived_at IS NULL
WHERE a.user_id = sqlc.arg(user_id) AND a.status = 'SUBMITTED'
  AND (sqlc.narg(chapter_id)::uuid IS NULL OR a.chapter_id = sqlc.narg(chapter_id))
ORDER BY a.completed_at DESC, a.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);
