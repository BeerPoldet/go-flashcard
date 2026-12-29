-- name: RevokeUserSession :exec
UPDATE user_sessions
SET
  firebase_cloud_messaging_token = NULL,
  updated_at = NOW(),
  revoked_at = NOW()
WHERE
  id = @id;
