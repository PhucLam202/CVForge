-- Section queries manage all editable CV sections. Every section belongs to a
-- CV, and service code should verify CV ownership before calling these queries.

-- Creates or updates the one-to-one profile section for a CV.
-- name: UpsertCVProfile :one
INSERT INTO cv_profiles (
    cv_id, full_name, headline, email, phone, location, linkedin_url, github_url, portfolio_url, summary
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (cv_id) DO UPDATE SET
    full_name = EXCLUDED.full_name,
    headline = EXCLUDED.headline,
    email = EXCLUDED.email,
    phone = EXCLUDED.phone,
    location = EXCLUDED.location,
    linkedin_url = EXCLUDED.linkedin_url,
    github_url = EXCLUDED.github_url,
    portfolio_url = EXCLUDED.portfolio_url,
    summary = EXCLUDED.summary,
    updated_at = NOW()
RETURNING id, cv_id, full_name, headline, email, phone, location, linkedin_url, github_url,
          portfolio_url, summary, created_at, updated_at;

-- Fetches the profile section for a CV.
-- name: GetCVProfile :one
SELECT id, cv_id, full_name, headline, email, phone, location, linkedin_url, github_url,
       portfolio_url, summary, created_at, updated_at
FROM cv_profiles
WHERE cv_id = $1;

-- Creates one work experience entry.
-- name: CreateCVExperience :one
INSERT INTO cv_experiences (
    cv_id, company, position, location, start_date, end_date, is_current,
    description, achievements, tech_stack, sort_order
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- Lists active work experience entries in display order.
-- name: ListCVExperiences :many
SELECT * FROM cv_experiences
WHERE cv_id = $1 AND deleted_at IS NULL
ORDER BY sort_order ASC, created_at ASC;

-- Updates one work experience entry that belongs to the CV.
-- name: UpdateCVExperience :one
UPDATE cv_experiences
SET company = $3,
    position = $4,
    location = $5,
    start_date = $6,
    end_date = $7,
    is_current = $8,
    description = $9,
    achievements = $10,
    tech_stack = $11,
    sort_order = $12,
    updated_at = NOW()
WHERE id = $1 AND cv_id = $2 AND deleted_at IS NULL
RETURNING *;

-- Soft deletes one work experience entry.
-- name: SoftDeleteCVExperience :exec
UPDATE cv_experiences
SET deleted_at = NOW(), updated_at = NOW()
WHERE id = $1 AND cv_id = $2 AND deleted_at IS NULL;

-- Creates one education entry.
-- name: CreateCVEducation :one
INSERT INTO cv_educations (cv_id, school, degree, field_of_study, start_date, end_date, description, sort_order)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- Lists active education entries in display order.
-- name: ListCVEducations :many
SELECT * FROM cv_educations
WHERE cv_id = $1 AND deleted_at IS NULL
ORDER BY sort_order ASC, created_at ASC;

-- Updates one education entry that belongs to the CV.
-- name: UpdateCVEducation :one
UPDATE cv_educations
SET school = $3,
    degree = $4,
    field_of_study = $5,
    start_date = $6,
    end_date = $7,
    description = $8,
    sort_order = $9,
    updated_at = NOW()
WHERE id = $1 AND cv_id = $2 AND deleted_at IS NULL
RETURNING *;

-- Soft deletes one education entry.
-- name: SoftDeleteCVEducation :exec
UPDATE cv_educations
SET deleted_at = NOW(), updated_at = NOW()
WHERE id = $1 AND cv_id = $2 AND deleted_at IS NULL;

-- Creates one skill entry.
-- name: CreateCVSkill :one
INSERT INTO cv_skills (cv_id, name, category, level, sort_order)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- Lists active skill entries in display order.
-- name: ListCVSkills :many
SELECT * FROM cv_skills
WHERE cv_id = $1 AND deleted_at IS NULL
ORDER BY sort_order ASC, created_at ASC;

-- Updates one skill entry that belongs to the CV.
-- name: UpdateCVSkill :one
UPDATE cv_skills
SET name = $3,
    category = $4,
    level = $5,
    sort_order = $6,
    updated_at = NOW()
WHERE id = $1 AND cv_id = $2 AND deleted_at IS NULL
RETURNING *;

-- Soft deletes one skill entry.
-- name: SoftDeleteCVSkill :exec
UPDATE cv_skills
SET deleted_at = NOW(), updated_at = NOW()
WHERE id = $1 AND cv_id = $2 AND deleted_at IS NULL;

-- Creates one project entry.
-- name: CreateCVProject :one
INSERT INTO cv_projects (cv_id, name, description, role, tech_stack, project_url, github_url, highlights, sort_order)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- Lists active project entries in display order.
-- name: ListCVProjects :many
SELECT * FROM cv_projects
WHERE cv_id = $1 AND deleted_at IS NULL
ORDER BY sort_order ASC, created_at ASC;

-- Updates one project entry that belongs to the CV.
-- name: UpdateCVProject :one
UPDATE cv_projects
SET name = $3,
    description = $4,
    role = $5,
    tech_stack = $6,
    project_url = $7,
    github_url = $8,
    highlights = $9,
    sort_order = $10,
    updated_at = NOW()
WHERE id = $1 AND cv_id = $2 AND deleted_at IS NULL
RETURNING *;

-- Soft deletes one project entry.
-- name: SoftDeleteCVProject :exec
UPDATE cv_projects
SET deleted_at = NOW(), updated_at = NOW()
WHERE id = $1 AND cv_id = $2 AND deleted_at IS NULL;

-- Creates one certificate entry.
-- name: CreateCVCertificate :one
INSERT INTO cv_certificates (cv_id, name, issuer, issued_date, credential_url, description, sort_order)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- Lists active certificate entries in display order.
-- name: ListCVCertificates :many
SELECT * FROM cv_certificates
WHERE cv_id = $1 AND deleted_at IS NULL
ORDER BY sort_order ASC, created_at ASC;

-- Updates one certificate entry that belongs to the CV.
-- name: UpdateCVCertificate :one
UPDATE cv_certificates
SET name = $3,
    issuer = $4,
    issued_date = $5,
    credential_url = $6,
    description = $7,
    sort_order = $8,
    updated_at = NOW()
WHERE id = $1 AND cv_id = $2 AND deleted_at IS NULL
RETURNING *;

-- Soft deletes one certificate entry.
-- name: SoftDeleteCVCertificate :exec
UPDATE cv_certificates
SET deleted_at = NOW(), updated_at = NOW()
WHERE id = $1 AND cv_id = $2 AND deleted_at IS NULL;
