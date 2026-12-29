-- +goose Up
CREATE TABLE IF NOT EXISTS user_sessions (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  device_id TEXT NOT NULL,
  device_name TEXT NOT NULL,
  platform TEXT NOT NULL CHECK (platform IN ('ios','android')),
  firebase_cloud_messaging_token TEXT,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  revoked_at TIMESTAMPTZ,
  updated_at TIMESTAMPTZ NOT NULL default NOW(),
  created_at TIMESTAMPTZ NOT NULL default NOW()
);

CREATE INDEX user_session_user_id_idx
  ON user_sessions (user_id);
CREATE UNIQUE INDEX user_session_firebase_cloud_messaging_uniq
  ON user_sessions (firebase_cloud_messaging_token) WHERE revoked_at IS NULL;
CREATE UNIQUE INDEX user_session_device_id_uniq
  ON user_sessions (device_id) WHERE revoked_at IS NULL;

-- +goose Down
DROP TABLE user_sessions;
