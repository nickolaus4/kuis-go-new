-- name: PremiumStatus :one
-- ends_at = akhir terjauh dari grant yang belum dicabut (termasuk yang antre).
SELECT COALESCE(bool_or(starts_at <= now()), FALSE)::boolean AS active,
       COALESCE(max(ends_at), now())::timestamptz AS ends_at
FROM premium_grants
WHERE user_id = $1 AND revoked_at IS NULL AND ends_at > now();

-- name: LockStudent :one
SELECT id FROM users WHERE id = $1 AND role = 'STUDENT' FOR UPDATE;

-- name: CreatePremiumGrant :exec
-- Masa premium menumpuk: mulai dari akhir grant terjauh yang masih berlaku.
INSERT INTO premium_grants (user_id, starts_at, ends_at, note, granted_by)
SELECT sqlc.arg(user_id), s.at, s.at + make_interval(months => sqlc.arg(months)::int), sqlc.arg(note), sqlc.arg(granted_by)
FROM (
  SELECT COALESCE(max(g.ends_at), now()) AS at FROM premium_grants g
  WHERE g.user_id = sqlc.arg(user_id) AND g.revoked_at IS NULL AND g.ends_at > now()
) s;

-- name: ListPremiumGrants :many
SELECT * FROM premium_grants WHERE user_id = $1 ORDER BY created_at DESC, id;

-- name: RevokePremiumGrant :execrows
UPDATE premium_grants SET revoked_at = COALESCE(revoked_at, now()) WHERE id = $1 AND user_id = $2;
