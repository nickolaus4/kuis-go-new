-- name: PickQuestions :many
-- Acak N soal terbit, lalu urutkan Mudah → Sedang → HOTS (acak di dalam tingkat).
SELECT s.id FROM (
  SELECT id, difficulty FROM questions
  WHERE subchapter_id = sqlc.arg(subchapter_id) AND is_published AND archived_at IS NULL
    AND (sqlc.narg(difficulty)::text IS NULL OR difficulty = sqlc.narg(difficulty))
  ORDER BY random()
  LIMIT sqlc.arg(row_limit)
) s
ORDER BY CASE s.difficulty WHEN 'EASY' THEN 1 WHEN 'MEDIUM' THEN 2 ELSE 3 END, random();

-- name: CreateAttempt :one
INSERT INTO quiz_attempts (user_id, subchapter_id, difficulty_mode, total_questions, time_limit_seconds, expires_at)
VALUES (sqlc.arg(user_id), sqlc.arg(subchapter_id), sqlc.arg(difficulty_mode), sqlc.arg(total_questions),
        sqlc.narg(time_limit_seconds)::int, now() + make_interval(secs => sqlc.narg(time_limit_seconds)::int))
RETURNING id;

-- name: InsertAttemptAnswer :exec
INSERT INTO attempt_answers (attempt_id, question_id, position) VALUES ($1, $2, $3);

-- name: GetAttemptForUser :one
SELECT sqlc.embed(a), s.title AS subchapter_title, s.chapter_id, c.title AS chapter_title, c.grade_id, s.youtube_video_id, s.reveal_answers,
       now()::timestamptz AS server_time
FROM quiz_attempts a
JOIN subchapters s ON s.id = a.subchapter_id
JOIN chapters c ON c.id = s.chapter_id
WHERE a.id = $1 AND a.user_id = $2;

-- name: ListAttemptItems :many
SELECT aa.question_id, aa.position, aa.selected_option_id, aa.is_correct,
       q.difficulty, q.question_md, q.image_asset_id, q.explanation_md, q.explanation_youtube_id
FROM attempt_answers aa
JOIN questions q ON q.id = aa.question_id
WHERE aa.attempt_id = $1
ORDER BY aa.position;

-- name: ListAttemptOptions :many
SELECT o.* FROM question_options o
JOIN attempt_answers aa ON aa.question_id = o.question_id
WHERE aa.attempt_id = $1
ORDER BY o.question_id, o.position;

-- name: LockAttemptForUpdate :one
-- expired: lewat batas waktu + toleransi simpan 10 detik.
SELECT sqlc.embed(a), COALESCE(now() > a.expires_at + interval '10 seconds', FALSE)::boolean AS expired
FROM quiz_attempts a
WHERE a.id = $1 AND a.user_id = $2
FOR UPDATE;

-- name: OptionBelongsToQuestion :one
SELECT EXISTS (SELECT 1 FROM question_options WHERE id = $1 AND question_id = $2);

-- name: SaveAnswer :execrows
UPDATE attempt_answers
SET selected_option_id = sqlc.narg(selected_option_id),
    answered_at = CASE WHEN sqlc.narg(selected_option_id)::uuid IS NULL THEN NULL ELSE now() END
WHERE attempt_id = sqlc.arg(attempt_id) AND question_id = sqlc.arg(question_id);

-- name: GradeAttemptAnswers :exec
UPDATE attempt_answers aa
SET is_correct = COALESCE((SELECT o.is_correct FROM question_options o WHERE o.id = aa.selected_option_id), FALSE)
WHERE aa.attempt_id = $1;

-- name: CountCorrectAnswers :one
SELECT count(*) FROM attempt_answers WHERE attempt_id = $1 AND is_correct;

-- name: FinalizeAttempt :one
UPDATE quiz_attempts
SET status = 'SUBMITTED', correct_count = sqlc.arg(correct_count)::smallint,
    score = sqlc.arg(score)::smallint, completed_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: GetActiveAttempt :one
SELECT * FROM quiz_attempts
WHERE user_id = $1 AND subchapter_id = $2 AND status = 'IN_PROGRESS'
  AND (expires_at IS NULL OR expires_at > now())
ORDER BY started_at DESC
LIMIT 1;


-- name: LockPracticeSlot :exec
-- Serialisasi mulai/submit latihan per (siswa, subbab) — ADR-019.
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(user_id)::uuid::text || '/' || sqlc.arg(subchapter_id)::uuid::text, 0));

-- name: PracticeState :one
-- Kedaluwarsa = definisi yang sama dengan LockAttemptForUpdate (toleransi 10 detik).
SELECT count(*) FILTER (WHERE status = 'SUBMITTED') AS submitted,
       count(*) FILTER (WHERE status = 'IN_PROGRESS'
         AND (expires_at IS NULL OR expires_at + interval '10 seconds' >= now())) AS open
FROM quiz_attempts
WHERE user_id = sqlc.arg(user_id) AND subchapter_id = sqlc.arg(subchapter_id);

-- name: ListInProgressAttempts :many
SELECT id, COALESCE(expires_at + interval '10 seconds' < now(), FALSE)::boolean AS expired
FROM quiz_attempts
WHERE user_id = sqlc.arg(user_id) AND subchapter_id = sqlc.arg(subchapter_id) AND status = 'IN_PROGRESS'
ORDER BY started_at, id;

-- name: GetLastSubmittedAttempt :one
SELECT * FROM quiz_attempts
WHERE user_id = $1 AND subchapter_id = $2 AND status = 'SUBMITTED'
ORDER BY completed_at DESC, id
LIMIT 1;