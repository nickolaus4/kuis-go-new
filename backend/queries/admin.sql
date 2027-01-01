-- name: AdminStats :one
SELECT
  (SELECT count(*) FROM users u WHERE u.role = 'STUDENT') AS students_total,
  (SELECT count(*) FROM users u WHERE u.role = 'STUDENT' AND (
     u.last_login_at >= now() - interval '7 days'
     OR u.created_at >= now() - interval '7 days'
     OR EXISTS (SELECT 1 FROM quiz_attempts a WHERE a.user_id = u.id AND a.started_at >= now() - interval '7 days')
  )) AS students_active_7d,
  (SELECT count(*) FROM quiz_attempts a WHERE a.status = 'SUBMITTED' AND a.completed_at >= now() - interval '7 days') AS attempts_7d,
  (SELECT count(*) FROM chapters c WHERE c.archived_at IS NULL AND c.is_published) AS chapters_published,
  (SELECT count(*) FROM chapters c WHERE c.archived_at IS NULL AND NOT c.is_published) AS chapters_draft,
  (SELECT count(*) FROM subchapters s WHERE s.archived_at IS NULL AND s.is_published) AS subchapters_published,
  (SELECT count(*) FROM subchapters s WHERE s.archived_at IS NULL AND NOT s.is_published) AS subchapters_draft,
  (SELECT count(*) FROM questions q WHERE q.archived_at IS NULL AND q.is_published) AS questions_published,
  (SELECT count(*) FROM questions q WHERE q.archived_at IS NULL AND NOT q.is_published) AS questions_draft;

-- name: AdminQuestionsByGrade :many
SELECT c.grade_id, count(*) AS total
FROM questions q
JOIN subchapters s ON s.id = q.subchapter_id
JOIN chapters c ON c.id = s.chapter_id
WHERE q.archived_at IS NULL
GROUP BY c.grade_id;

-- name: AdminHardestQuestions :many
SELECT q.id AS question_id, left(q.question_md, 120)::text AS excerpt, s.title AS subchapter_title, c.title AS chapter_title,
       count(*) AS answers,
       round(count(*) FILTER (WHERE aa.is_correct)::numeric / count(*), 4)::float8 AS correct_rate
FROM attempt_answers aa
JOIN questions q ON q.id = aa.question_id AND q.is_published AND q.archived_at IS NULL
JOIN subchapters s ON s.id = q.subchapter_id
JOIN chapters c ON c.id = s.chapter_id
WHERE aa.is_correct IS NOT NULL AND aa.selected_option_id IS NOT NULL
GROUP BY q.id, s.title, c.title
HAVING count(*) >= 5
ORDER BY correct_rate, answers DESC, q.id
LIMIT 5;

-- name: ListStudents :many
SELECT u.id, u.name, u.email, u.grade_level, u.is_active, u.created_at, u.last_login_at,
       (SELECT count(*) FROM quiz_attempts a WHERE a.user_id = u.id) AS attempts_count,
       count(*) OVER () AS total
FROM users u
WHERE u.role = 'STUDENT'
  AND (sqlc.narg(search)::text IS NULL OR u.name ILIKE '%' || sqlc.narg(search) || '%' OR u.email ILIKE '%' || sqlc.narg(search) || '%')
  AND (sqlc.narg(grade)::smallint IS NULL OR u.grade_level = sqlc.narg(grade))
  AND (sqlc.narg(active)::boolean IS NULL OR u.is_active = sqlc.narg(active))
ORDER BY u.created_at DESC, u.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: GetStudent :one
SELECT u.id, u.name, u.email, u.grade_level, u.is_active, u.created_at, u.last_login_at,
       (SELECT count(*) FROM quiz_attempts a WHERE a.user_id = u.id) AS attempts_count
FROM users u WHERE u.id = $1 AND u.role = 'STUDENT';

-- name: UpdateStudent :execrows
UPDATE users SET
  is_active = COALESCE(sqlc.narg(is_active)::boolean, is_active),
  grade_level = COALESCE(sqlc.narg(grade_level)::smallint, grade_level)
WHERE id = sqlc.arg(id) AND role = 'STUDENT';

-- name: UpdateProfile :one
UPDATE users SET
  name = COALESCE(sqlc.narg(name)::text, name),
  grade_level = COALESCE(sqlc.narg(grade_level)::smallint, grade_level)
WHERE id = sqlc.arg(id)
RETURNING *;
