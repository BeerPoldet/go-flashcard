-- name: SelectAccountByProvider :one
SELECT
  accounts.user_id AS account_user_id,
  accounts.provider AS account_provider,
  accounts.provider_user_id AS account_provider_user_id,
  accounts.email AS account_email
FROM accounts
WHERE
  provider = @provider
  AND provider_user_id = @provider_user_id;

-- name: InsertUser :one
INSERT INTO users (
  display_name,
  email,
  email_verified_at,
  phone,
  phone_verified_at,
  avatar_url
)
VALUES (
  @display_name,
  @email,
  @email_verified_at,
  @phone,
  @phone_verified_at,
  @avatar_url
)
RETURNING id;

-- name: InsertAccount :exec
INSERT INTO accounts (
  provider,
  provider_user_id,
  user_id,
  email
)
VALUES (
  @provider,
  @provider_user_id,
  @user_id,
  @email
);

-- name: UpdateAccountLastLogin :exec
UPDATE accounts SET
  last_login_at = NOW()
WHERE provider = @provider AND provider_user_id = @provider_user_id;
