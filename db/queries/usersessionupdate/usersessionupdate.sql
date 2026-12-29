-- name: ClearExistingFirebaseCloudMessagingToken :exec
UPDATE user_sessions
SET
  firebase_cloud_messaging_token = NULL,
  updated_at = NOW()
WHERE
  id <> @id
  AND firebase_cloud_messaging_token = @firebase_cloud_messaging_token
  AND revoked_at IS NULL;

-- name: UpdateFirebaseCloudMessagingByID :execrows
UPDATE user_sessions
SET
  firebase_cloud_messaging_token = @firebase_cloud_messaging_token,
  updated_at = NOW()
WHERE
  id = @id
  AND revoked_at IS NULL;
