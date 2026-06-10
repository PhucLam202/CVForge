CREATE TABLE cv_editor_states (
    cv_id UUID PRIMARY KEY REFERENCES cvs(id) ON DELETE CASCADE,
    section_order JSONB NOT NULL DEFAULT '[]'::jsonb,
    section_display_by_id JSONB NOT NULL DEFAULT '{}'::jsonb,
    layout_density VARCHAR(50) NOT NULL DEFAULT 'comfortable',
    header_layout VARCHAR(50) NOT NULL DEFAULT 'stacked',
    page_layout VARCHAR(50) NOT NULL DEFAULT 'a4',
    text_styles JSONB NOT NULL DEFAULT '{}'::jsonb,
    font_family VARCHAR(100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT cv_editor_states_section_order_check CHECK (jsonb_typeof(section_order) = 'array'),
    CONSTRAINT cv_editor_states_section_display_check CHECK (jsonb_typeof(section_display_by_id) = 'object'),
    CONSTRAINT cv_editor_states_text_styles_check CHECK (jsonb_typeof(text_styles) = 'object')
);

INSERT INTO cv_editor_states (cv_id)
SELECT id
FROM cvs
WHERE deleted_at IS NULL
ON CONFLICT (cv_id) DO NOTHING;
