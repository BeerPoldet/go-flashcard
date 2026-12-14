-- name: SelectRefreshTokenForUpdate :one
SELECT
  refresh_tokens.id
FROM refresh_tokens
WHERE
  user_id = @user_id
  AND jti = @jti
  AND used_at IS NULL
  AND revoked_at IS NULL
  AND expires_at > NOW()
FOR UPDATE;

-- name: InsertRefreshToken :one
INSERT INTO refresh_tokens (
  user_id,
  jti,
  expires_at
)
VALUES (
  @user_id,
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
  AND jti = @jti
  AND used_at IS NULL
RETURNING id;
