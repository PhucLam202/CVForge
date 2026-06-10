-- CV queries handle metadata, ownership checks, public lookup, and state
-- changes. Section data lives in sections.sql.

-- Creates the main CV metadata row.
-- name: CreateCV :one
INSERT INTO cvs (
    user_id, title, slug, target_role, target_level, target_country, language,
    template_code, theme_color, cover_image_url
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, user_id, title, slug, target_role, target_level, target_country, language,
          template_code, theme_color, cover_image_url, is_public, version, created_at, updated_at;

-- Creates the empty one-to-one profile row after a CV is created.
-- name: CreateEmptyProfile :one
INSERT INTO cv_profiles (cv_id)
VALUES ($1)
RETURNING id, cv_id, full_name, headline, email, phone, location, linkedin_url, github_url,
          portfolio_url, summary, created_at, updated_at;

-- Checks whether a slug is already taken before inserting a CV.
-- name: SlugExists :one
SELECT EXISTS (
    SELECT 1 FROM cvs WHERE slug = $1
) AS exists;

-- Lists current user's CVs with optional text search.
-- name: ListUserCVs :many
SELECT id, user_id, title, slug, target_role, target_level, target_country, language,
       template_code, theme_color, cover_image_url, is_public, version, created_at, updated_at
FROM cvs
WHERE user_id = $1
  AND deleted_at IS NULL
  AND ($2::text IS NULL OR title ILIKE '%' || $2 || '%' OR target_role ILIKE '%' || $2 || '%')
ORDER BY updated_at DESC
LIMIT $3 OFFSET $4;

-- Counts current user's CVs for pagination metadata.
-- name: CountUserCVs :one
SELECT COUNT(*)::int
FROM cvs
WHERE user_id = $1
  AND deleted_at IS NULL
  AND ($2::text IS NULL OR title ILIKE '%' || $2 || '%' OR target_role ILIKE '%' || $2 || '%');

-- Fetches a CV only if it belongs to the current user.
-- name: GetCVForOwner :one
SELECT id, user_id, title, slug, target_role, target_level, target_country, language,
       template_code, theme_color, cover_image_url, is_public, version, created_at, updated_at
FROM cvs
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- Locks a CV row for multi-step owner operations that must not race with other
-- writers in the same transaction.
-- name: LockCVForOwner :one
SELECT id
FROM cvs
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL
FOR UPDATE;

-- Updates high-level metadata while keeping slug stable. The version predicate
-- prevents lost updates when two clients edit the same CV at the same time.
-- name: UpdateCVMeta :one
UPDATE cvs
SET title = $3,
    target_role = $4,
    target_level = $5,
    target_country = $6,
    language = $7,
    cover_image_url = $8,
    version = version + 1,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND version = $9 AND deleted_at IS NULL
RETURNING id, user_id, title, slug, target_role, target_level, target_country, language,
          template_code, theme_color, cover_image_url, is_public, version, created_at, updated_at;

-- Soft deletes a CV. Public and private queries ignore deleted rows.
-- name: SoftDeleteCV :exec
UPDATE cvs
SET deleted_at = NOW(),
    version = version + 1,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL;

-- Changes a CV template after the service verifies the template is active.
-- name: SetCVTemplate :one
UPDATE cvs
SET template_code = $3,
    version = version + 1,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND version = $4 AND deleted_at IS NULL
RETURNING id, user_id, title, slug, target_role, target_level, target_country, language,
          template_code, theme_color, cover_image_url, is_public, version, created_at, updated_at;

-- Changes a CV theme color after the service verifies the color is supported.
-- name: SetCVTheme :one
UPDATE cvs
SET theme_color = $3,
    version = version + 1,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND version = $4 AND deleted_at IS NULL
RETURNING id, user_id, title, slug, target_role, target_level, target_country, language,
          template_code, theme_color, cover_image_url, is_public, version, created_at, updated_at;

-- Increments the CV version after an editor-state save succeeds.
-- name: BumpCVVersion :one
UPDATE cvs
SET version = version + 1,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND version = $3 AND deleted_at IS NULL
RETURNING id, user_id, version;

-- Publishes or unpublishes a CV after the service validates publish rules.
-- name: SetCVPublicStatus :one
UPDATE cvs
SET is_public = $3,
    version = version + 1,
    updated_at = NOW()
WHERE id = $1 AND user_id = $2 AND version = $4 AND deleted_at IS NULL
RETURNING id, user_id, title, slug, target_role, target_level, target_country, language,
          template_code, theme_color, cover_image_url, is_public, version, created_at, updated_at;

-- Fetches a CV by public slug. Private or deleted CVs return no rows.
-- name: GetPublicCVBySlug :one
SELECT id, user_id, title, slug, target_role, target_level, target_country, language,
       template_code, theme_color, cover_image_url, is_public, version, created_at, updated_at
FROM cvs
WHERE slug = $1 AND is_public = true AND deleted_at IS NULL;
