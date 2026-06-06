-- Template queries expose active templates and validate template choices.

-- name: ListActiveTemplates :many
SELECT id, code, name, description, preview_image_url, supported_colors, is_active, created_at, updated_at
FROM templates
WHERE is_active = true
ORDER BY name ASC;

-- Fetches a template by code for validation and supported color checks.
-- name: GetTemplateByCode :one
SELECT id, code, name, description, preview_image_url, supported_colors, is_active, created_at, updated_at
FROM templates
WHERE code = $1;
