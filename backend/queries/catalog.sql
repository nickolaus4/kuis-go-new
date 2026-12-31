-- name: ListCatalogGrades :many
SELECT g.id, g.name, count(c.id) AS chapter_count
FROM grades g
LEFT JOIN chapters c ON c.grade_id = g.id AND c.is_published AND c.archived_at IS NULL
GROUP BY g.id
ORDER BY g.sort_order;

-- name: ListCatalogChapters :many
-- Bab terbit satu kelas beserta hitungan soal terbit.
SELECT c.id, c.title, c.sort_order, c.is_premium,
       (c.youtube_video_id IS NOT NULL)::boolean AS has_video,
       count(q.id) FILTER (WHERE q.difficulty = 'EASY') AS easy,
       count(q.id) FILTER (WHERE q.difficulty = 'MEDIUM') AS medium,
       count(q.id) FILTER (WHERE q.difficulty = 'HOTS') AS hots,
       count(q.id) AS total
FROM chapters c
LEFT JOIN questions q ON q.chapter_id = c.id AND q.is_published AND q.archived_at IS NULL
WHERE c.grade_id = $1 AND c.is_published AND c.archived_at IS NULL
GROUP BY c.id
ORDER BY c.sort_order, c.created_at, c.id;
