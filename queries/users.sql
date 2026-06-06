-- User queries are used by auth and profile modules.

-- name: CreateUser :one
INSERT INTO users (email, password_hash, full_name)
VALUES ($1, $2, $3)
RETURNING id, email, full_name, avatar_url, created_at, updated_at;

-- Fetches a public user profile by ID.
-- name: GetUserByID :one
SELECT id, email, full_name, avatar_url, created_at, updated_at
FROM users
WHERE id = $1 AND deleted_at IS NULL;

-- Fetches login data by email. Includes password_hash only because login needs
-- to verify the submitted password.
-- name: GetUserByEmail :one
SELECT id, email, password_hash, full_name, avatar_url, created_at, updated_at
FROM users
WHERE email = $1 AND deleted_at IS NULL;

-- Updates basic account profile data.
-- name: UpdateUserProfile :one
UPDATE users
SET full_name = $2,
    avatar_url = $3,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, email, full_name, avatar_url, created_at, updated_at;
