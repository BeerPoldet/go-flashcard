-- name: SelectRefreshTokenForUpdate :one
SELECT
  rt.id AS refresh_token_id
FROM refresh_tokens rt
JOIN user_sessions us ON us.id = rt.session_id
WHERE
  rt.user_id = @user_id
  AND rt.session_id = @session_id
  AND rt.jti = @jti
  AND rt.used_at IS NULL
  AND rt.revoked_at IS NULL
  AND rt.expires_at > NOW()
  AND us.revoked_at IS NULL
FOR UPDATE OF rt;

-- name: InsertRefreshToken :one
INSERT INTO refresh_tokens (
  user_id,
  session_id,
  jti,
  expires_at
)
VALUES (
  @user_id,
  @session_id,
  @jti,
  @expires_at
)
RETURNING id;

-- name: UpdateRefreshTokenUsedAt :one
UPDATE refresh_tokens
SET
  used_at = NOW()
WHERE
  user_id = @user_id
  AND session_id = @session_id
  AND jti = @jti
  AND used_at IS NULL
RETURNING id;
