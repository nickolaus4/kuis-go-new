-- name: UpsertSubchapterProgress :exec
INSERT INTO user_subchapter_progress
  (user_id, subchapter_id, best_score, last_score, attempts_count, total_correct, total_answered, accuracy_pct, last_attempt_at)
VALUES (sqlc.arg(user_id), sqlc.arg(subchapter_id), sqlc.arg(score)::smallint, sqlc.arg(score)::smallint, 1,
        sqlc.arg(correct)::int, sqlc.arg(total)::int,
        round(sqlc.arg(correct)::int * 100.0 / sqlc.arg(total)::int, 2), sqlc.arg(attempted_at))
ON CONFLICT (user_id, subchapter_id) DO UPDATE SET
  best_score      = GREATEST(user_subchapter_progress.best_score, EXCLUDED.best_score),
  last_score      = EXCLUDED.last_score,
  attempts_count  = user_subchapter_progress.attempts_count + 1,
  total_correct   = user_subchapter_progress.total_correct + EXCLUDED.total_correct,
  total_answered  = user_subchapter_progress.total_answered + EXCLUDED.total_answered,
  accuracy_pct    = round((user_subchapter_progress.total_correct + EXCLUDED.total_correct) * 100.0
                          / (user_subchapter_progress.total_answered + EXCLUDED.total_answered), 2),
  last_attempt_at = EXCLUDED.last_attempt_at,
  updated_at      = now();

-- name: GetSubchapterProgress :one
SELECT best_score, last_score, attempts_count, accuracy_pct::float8 AS accuracy_pct
FROM user_subchapter_progress WHERE user_id = $1 AND subchapter_id = $2;

-- name: ListProgressForUser :many
SELECT p.subchapter_id, s.title AS subchapter_title, s.chapter_id, c.title AS chapter_title, c.grade_id,
       p.best_score, p.last_score, p.accuracy_pct::float8 AS accuracy_pct,
       p.attempts_count, p.total_correct, p.total_answered, p.last_attempt_at,
       s.reveal_answers, last.id AS last_attempt_id
FROM user_subchapter_progress p
JOIN subchapters s ON s.id = p.subchapter_id AND s.is_published AND s.archived_at IS NULL
JOIN chapters c ON c.id = s.chapter_id AND c.is_published AND c.archived_at IS NULL
LEFT JOIN LATERAL (
  SELECT a.id FROM quiz_attempts a
  WHERE a.user_id = p.user_id AND a.subchapter_id = p.subchapter_id AND a.status = 'SUBMITTED'
  ORDER BY a.completed_at DESC, a.id
  LIMIT 1
) last ON TRUE
WHERE p.user_id = $1
ORDER BY c.grade_id, c.sort_order, s.sort_order, s.id;

-- name: ListNotStartedSubchapters :many
SELECT s.id, s.title, s.chapter_id, c.title AS chapter_title
FROM subchapters s
JOIN chapters c ON c.id = s.chapter_id AND c.is_published AND c.archived_at IS NULL
WHERE c.grade_id = sqlc.arg(grade_id) AND s.is_published AND s.archived_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM user_subchapter_progress p WHERE p.subchapter_id = s.id AND p.user_id = sqlc.arg(user_id))
ORDER BY c.sort_order, s.sort_order, s.id;

-- name: ListSubmittedAttempts :many
SELECT sqlc.embed(a), s.title AS subchapter_title, c.title AS chapter_title, count(*) OVER () AS total
FROM quiz_attempts a
JOIN subchapters s ON s.id = a.subchapter_id AND s.is_published AND s.archived_at IS NULL
JOIN chapters c ON c.id = s.chapter_id AND c.is_published AND c.archived_at IS NULL
WHERE a.user_id = sqlc.arg(user_id) AND a.status = 'SUBMITTED'
  AND (sqlc.narg(subchapter_id)::uuid IS NULL OR a.subchapter_id = sqlc.narg(subchapter_id))
ORDER BY a.completed_at DESC, a.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);
