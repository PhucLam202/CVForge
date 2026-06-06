CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- users stores application accounts. Passwords are stored as bcrypt hashes, not
-- plain text.
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    full_name VARCHAR(255),
    avatar_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

-- refresh_tokens stores hashed refresh tokens so leaked database rows cannot be
-- used directly as login credentials.
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- templates defines available CV layouts and their supported theme colors.
CREATE TABLE templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    preview_image_url TEXT,
    supported_colors JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- cvs stores high-level resume metadata. Detailed sections are stored in their
-- own tables so each section can be edited and sorted independently.
CREATE TABLE cvs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL UNIQUE,
    target_role VARCHAR(255),
    target_level VARCHAR(50),
    target_country VARCHAR(100),
    language VARCHAR(20) NOT NULL DEFAULT 'en',
    template_code VARCHAR(100) NOT NULL DEFAULT 'modern-01' REFERENCES templates(code),
    theme_color VARCHAR(50) NOT NULL DEFAULT 'blue',
    is_public BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT cvs_target_level_check CHECK (
        target_level IS NULL OR target_level IN ('intern', 'fresher', 'junior', 'middle', 'senior')
    ),
    CONSTRAINT cvs_language_check CHECK (language IN ('en', 'vi'))
);

-- cv_profiles is a one-to-one profile section for each CV.
CREATE TABLE cv_profiles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    cv_id UUID NOT NULL UNIQUE REFERENCES cvs(id) ON DELETE CASCADE,
    full_name VARCHAR(255),
    headline VARCHAR(255),
    email VARCHAR(255),
    phone VARCHAR(100),
    location VARCHAR(255),
    linkedin_url TEXT,
    github_url TEXT,
    portfolio_url TEXT,
    summary TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- cv_experiences stores repeatable work experience entries.
CREATE TABLE cv_experiences (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    cv_id UUID NOT NULL REFERENCES cvs(id) ON DELETE CASCADE,
    company VARCHAR(255) NOT NULL,
    position VARCHAR(255) NOT NULL,
    location VARCHAR(255),
    start_date DATE,
    end_date DATE,
    is_current BOOLEAN NOT NULL DEFAULT false,
    description TEXT,
    achievements JSONB NOT NULL DEFAULT '[]'::jsonb,
    tech_stack JSONB NOT NULL DEFAULT '[]'::jsonb,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT cv_experiences_current_end_date_check CHECK (NOT is_current OR end_date IS NULL)
);

-- cv_educations stores repeatable education entries.
CREATE TABLE cv_educations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    cv_id UUID NOT NULL REFERENCES cvs(id) ON DELETE CASCADE,
    school VARCHAR(255) NOT NULL,
    degree VARCHAR(255),
    field_of_study VARCHAR(255),
    start_date DATE,
    end_date DATE,
    description TEXT,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

-- cv_skills stores repeatable skill entries.
CREATE TABLE cv_skills (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    cv_id UUID NOT NULL REFERENCES cvs(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    category VARCHAR(100),
    level VARCHAR(50),
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT cv_skills_level_check CHECK (
        level IS NULL OR level IN ('beginner', 'intermediate', 'advanced', 'expert')
    )
);

-- cv_projects stores repeatable project entries.
CREATE TABLE cv_projects (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    cv_id UUID NOT NULL REFERENCES cvs(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    role VARCHAR(255),
    tech_stack JSONB NOT NULL DEFAULT '[]'::jsonb,
    project_url TEXT,
    github_url TEXT,
    highlights JSONB NOT NULL DEFAULT '[]'::jsonb,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

-- cv_certificates stores repeatable certificate or credential entries.
CREATE TABLE cv_certificates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    cv_id UUID NOT NULL REFERENCES cvs(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    issuer VARCHAR(255),
    issued_date DATE,
    credential_url TEXT,
    description TEXT,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

-- ai_reviews stores every review result plus a CV snapshot from review time.
CREATE TABLE ai_reviews (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    cv_id UUID NOT NULL REFERENCES cvs(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    overall_score INT,
    ats_score INT,
    clarity_score INT,
    impact_score INT,
    structure_score INT,
    keyword_score INT,
    grammar_score INT,
    feedback_json JSONB,
    cv_snapshot_json JSONB,
    raw_ai_response TEXT,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ NULL,
    CONSTRAINT ai_reviews_status_check CHECK (status IN ('pending', 'processing', 'completed', 'failed')),
    CONSTRAINT ai_reviews_scores_check CHECK (
        (overall_score IS NULL OR overall_score BETWEEN 0 AND 100)
        AND (ats_score IS NULL OR ats_score BETWEEN 0 AND 100)
        AND (clarity_score IS NULL OR clarity_score BETWEEN 0 AND 100)
        AND (impact_score IS NULL OR impact_score BETWEEN 0 AND 100)
        AND (structure_score IS NULL OR structure_score BETWEEN 0 AND 100)
        AND (keyword_score IS NULL OR keyword_score BETWEEN 0 AND 100)
        AND (grammar_score IS NULL OR grammar_score BETWEEN 0 AND 100)
    )
);

-- ai_usage_logs stores provider usage for quota tracking and future billing.
CREATE TABLE ai_usage_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    cv_id UUID REFERENCES cvs(id) ON DELETE SET NULL,
    action VARCHAR(100) NOT NULL,
    provider VARCHAR(100),
    model VARCHAR(100),
    input_tokens INT NOT NULL DEFAULT 0,
    output_tokens INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes below support ownership checks, public CV lookups, section listing,
-- and AI quota/history queries.
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_cvs_user_id ON cvs(user_id);
CREATE INDEX idx_cvs_slug_public ON cvs(slug) WHERE is_public = true AND deleted_at IS NULL;
CREATE INDEX idx_cv_experiences_cv_id ON cv_experiences(cv_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_cv_educations_cv_id ON cv_educations(cv_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_cv_skills_cv_id ON cv_skills(cv_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_cv_projects_cv_id ON cv_projects(cv_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_cv_certificates_cv_id ON cv_certificates(cv_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_ai_reviews_cv_id ON ai_reviews(cv_id);
CREATE INDEX idx_ai_reviews_user_id ON ai_reviews(user_id);
CREATE INDEX idx_ai_usage_logs_user_action_created ON ai_usage_logs(user_id, action, created_at);
