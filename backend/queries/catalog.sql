-- name: ListCatalogGrades :many
SELECT g.id, g.name, count(c.id) AS chapter_count
FROM grades g
LEFT JOIN chapters c ON c.grade_id = g.id AND c.is_published AND c.archived_at IS NULL
  AND EXISTS (SELECT 1 FROM subchapters s WHERE s.chapter_id = c.id AND s.is_published AND s.archived_at IS NULL)
GROUP BY g.id
ORDER BY g.sort_order;

-- name: ListCatalogChapters :many
-- Bab terbit satu kelas yang punya >= 1 subbab terbit. locked_count dihitung di Go dari premium_count.
SELECT c.id, c.title, c.sort_order,
       count(s.id) AS subchapter_count,
       count(s.id) FILTER (WHERE s.is_premium) AS premium_count,
       bool_or(s.youtube_video_id IS NOT NULL)::boolean AS has_video
FROM chapters c
JOIN subchapters s ON s.chapter_id = c.id AND s.is_published AND s.archived_at IS NULL
WHERE c.grade_id = $1 AND c.is_published AND c.archived_at IS NULL
GROUP BY c.id
ORDER BY c.sort_order, c.created_at, c.id;

-- name: ListCatalogSubchapters :many
-- Subbab terbit satu bab + hitungan soal terbit; sumber daftar sekaligus tetangga sebelum/sesudah.
SELECT s.id, s.title, s.sort_order, s.is_premium,
       (s.youtube_video_id IS NOT NULL)::boolean AS has_video,
       count(q.id) FILTER (WHERE q.difficulty = 'EASY') AS easy,
       count(q.id) FILTER (WHERE q.difficulty = 'MEDIUM') AS medium,
       count(q.id) FILTER (WHERE q.difficulty = 'HOTS') AS hots,
       count(q.id) AS total
FROM subchapters s
LEFT JOIN questions q ON q.subchapter_id = s.id AND q.is_published AND q.archived_at IS NULL
WHERE s.chapter_id = $1 AND s.is_published AND s.archived_at IS NULL
GROUP BY s.id
ORDER BY s.sort_order, s.created_at, s.id;
