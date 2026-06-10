-- Editor state queries persist the visual layout state needed to restore the
-- exact CV editor experience after reload.

-- Creates the default editor state row when a CV is created.
-- name: CreateEmptyCVEditorState :one
INSERT INTO cv_editor_states (
    cv_id
)
VALUES ($1)
RETURNING cv_id, section_order, section_display_by_id, layout_density, header_layout,
          page_layout, text_styles, font_family, created_at, updated_at;

-- Fetches the editor state for a CV.
-- name: GetCVEditorState :one
SELECT cv_id, section_order, section_display_by_id, layout_density, header_layout,
       page_layout, text_styles, font_family, created_at, updated_at
FROM cv_editor_states
WHERE cv_id = $1;

-- Creates or updates the editor state and returns the persisted row.
-- name: UpsertCVEditorState :one
INSERT INTO cv_editor_states (
    cv_id, section_order, section_display_by_id, layout_density, header_layout,
    page_layout, text_styles, font_family
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (cv_id) DO UPDATE SET
    section_order = EXCLUDED.section_order,
    section_display_by_id = EXCLUDED.section_display_by_id,
    layout_density = EXCLUDED.layout_density,
    header_layout = EXCLUDED.header_layout,
    page_layout = EXCLUDED.page_layout,
    text_styles = EXCLUDED.text_styles,
    font_family = EXCLUDED.font_family,
    updated_at = NOW()
RETURNING cv_id, section_order, section_display_by_id, layout_density, header_layout,
          page_layout, text_styles, font_family, created_at, updated_at;
